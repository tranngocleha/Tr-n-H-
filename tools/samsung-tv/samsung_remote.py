#!/usr/bin/env python3
"""Điều khiển tivi Samsung (Tizen, khoảng 2016 trở đi) qua mạng LAN.

Chạy không tham số để mở cửa sổ remote, hoặc truyền lệnh:

    python samsung_remote.py info
    python samsung_remote.py volup volup mute
    python samsung_remote.py --ip 10.10.254.20 home

Chỉ dùng thư viện có sẵn của Python 3.8+.
"""

import argparse
import base64
import http.client
import json
import os
import queue
import re
import select
import socket
import ssl
import struct
import sys
import threading
import time
import urllib.parse
from pathlib import Path

DEFAULT_IP = "10.10.254.17"
APP_NAME = "LanAdmin Remote"
CONFIG_PATH = Path.home() / ".samsung_remote.json"
CONNECT_TIMEOUT = 5
ALLOW_TIMEOUT = 40  # thời gian chờ người dùng bấm "Cho phép" trên tivi
KEY_DELAY = 0.3

KEYS = {
    "power": "KEY_POWER", "source": "KEY_SOURCE", "home": "KEY_HOME",
    "menu": "KEY_MENU", "back": "KEY_RETURN", "exit": "KEY_EXIT",
    "up": "KEY_UP", "down": "KEY_DOWN", "left": "KEY_LEFT",
    "right": "KEY_RIGHT", "ok": "KEY_ENTER",
    "volup": "KEY_VOLUP", "voldown": "KEY_VOLDOWN", "mute": "KEY_MUTE",
    "chup": "KEY_CHUP", "chdown": "KEY_CHDOWN",
    "play": "KEY_PLAY", "pause": "KEY_PAUSE", "stop": "KEY_STOP",
    **{str(n): "KEY_%d" % n for n in range(10)},
}


class TvError(Exception):
    """Lỗi có thông báo để hiện thẳng cho người dùng."""


class ConnectionLost(TvError):
    pass


# --- Cấu hình (mã cho phép và địa chỉ MAC của từng tivi) ---------------------

def load_config():
    try:
        data = json.loads(CONFIG_PATH.read_text(encoding="utf-8"))
        return data if isinstance(data, dict) else {}
    except (OSError, ValueError):
        return {}


def save_config(ip, **values):
    config = load_config()
    config.setdefault(ip, {}).update(values)
    # Mã cho phép điều khiển được tivi nên chỉ chủ tài khoản được đọc.
    fd = os.open(str(CONFIG_PATH), os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        json.dump(config, f, indent=2)


# --- WebSocket tối giản ------------------------------------------------------

class WebSocket:
    def __init__(self, host, port, path, secure):
        self.buffer = b""
        self.sock = socket.create_connection((host, port), CONNECT_TIMEOUT)
        try:
            if secure:
                # Tivi dùng chứng chỉ tự ký nên không có gì để xác minh.
                context = ssl.create_default_context()
                context.check_hostname = False
                context.verify_mode = ssl.CERT_NONE
                self.sock = context.wrap_socket(self.sock, server_hostname=host)
            self._handshake(host, port, path)
        except BaseException:
            self.sock.close()
            raise

    def _handshake(self, host, port, path):
        key = base64.b64encode(os.urandom(16)).decode()
        self.sock.sendall((
            "GET %s HTTP/1.1\r\nHost: %s:%d\r\nUpgrade: websocket\r\n"
            "Connection: Upgrade\r\nSec-WebSocket-Key: %s\r\n"
            "Sec-WebSocket-Version: 13\r\n\r\n" % (path, host, port, key)
        ).encode())
        while b"\r\n\r\n" not in self.buffer:
            if len(self.buffer) > 65536:
                raise ConnectionLost("Tivi trả lời không đúng định dạng.")
            self._fill()
        head, self.buffer = self.buffer.split(b"\r\n\r\n", 1)
        status = head.split(b"\r\n", 1)[0].decode("latin-1")
        if " 101" not in status:
            raise TvError("Tivi từ chối kết nối điều khiển (%s)." % status)

    def _fill(self):
        chunk = self.sock.recv(65536)
        if not chunk:
            raise ConnectionLost("Tivi đã ngắt kết nối.")
        self.buffer += chunk

    def _take(self, count):
        while len(self.buffer) < count:
            self._fill()
        data, self.buffer = self.buffer[:count], self.buffer[count:]
        return data

    def _send_frame(self, opcode, payload):
        size = len(payload)
        if size < 126:
            header = struct.pack("!BB", 0x80 | opcode, 0x80 | size)
        elif size < 65536:
            header = struct.pack("!BBH", 0x80 | opcode, 0x80 | 126, size)
        else:
            header = struct.pack("!BBQ", 0x80 | opcode, 0x80 | 127, size)
        mask = os.urandom(4)
        masked = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
        self.sock.sendall(header + mask + masked)

    def send(self, text):
        self._send_frame(0x1, text.encode())

    def receive(self, timeout):
        """Trả về tin nhắn văn bản tiếp theo."""
        deadline = time.monotonic() + timeout
        message = b""
        while True:
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise socket.timeout()
            self.sock.settimeout(remaining)
            first, second = self._take(2)
            size = second & 0x7F
            if size == 126:
                size = struct.unpack("!H", self._take(2))[0]
            elif size == 127:
                size = struct.unpack("!Q", self._take(8))[0]
            payload = self._take(size)
            opcode = first & 0x0F
            if opcode == 0x8:
                raise ConnectionLost("Tivi đã ngắt kết nối.")
            if opcode == 0x9:
                self._send_frame(0xA, payload)
            elif opcode in (0x0, 0x1, 0x2):
                message += payload
                if first & 0x80:
                    return message.decode("utf-8", "replace")

    def drain(self):
        """Xử lý những gì tivi đã gửi; báo ConnectionLost nếu tivi đã ngắt."""
        while self._has_data():
            try:
                self.receive(1)
            except socket.timeout:
                return

    def _has_data(self):
        if self.buffer or (isinstance(self.sock, ssl.SSLSocket) and self.sock.pending()):
            return True
        return bool(select.select([self.sock], [], [], 0)[0])

    def close(self):
        try:
            self._send_frame(0x8, b"")
        except OSError:
            pass
        self.sock.close()


# --- Tivi --------------------------------------------------------------------

class SamsungTv:
    def __init__(self, ip):
        self.ip = ip
        self.ws = None

    def info(self):
        """Đọc thông tin tivi và nhớ địa chỉ MAC để bật tivi sau này."""
        try:
            data = self._get_info()
        except (OSError, ValueError):
            raise TvError(
                "Không thấy tivi Samsung ở %s. Kiểm tra: tivi đang bật, máy này "
                "cùng mạng với tivi, và IP của tivi chưa đổi." % self.ip) from None
        device = data.get("device") if isinstance(data, dict) else None
        if not isinstance(device, dict):
            raise TvError("Thiết bị ở %s không phải tivi Samsung hỗ trợ." % self.ip)
        mac = device.get("wifiMac", "")
        if parse_mac(mac) and load_config().get(self.ip, {}).get("mac") != mac:
            save_config(self.ip, mac=mac)
        return device

    def _get_info(self):
        # http.client không dùng proxy hệ thống, đúng ý với địa chỉ trong LAN.
        connection = http.client.HTTPConnection(self.ip, 8001, timeout=CONNECT_TIMEOUT)
        try:
            connection.request("GET", "/api/v2/")
            return json.loads(connection.getresponse().read())
        except http.client.HTTPException as error:
            raise ValueError(str(error)) from None
        finally:
            connection.close()

    def connect(self):
        self.close()
        device = self.info()
        secure = str(device.get("TokenAuthSupport", "")).lower() == "true"
        token = load_config().get(self.ip, {}).get("token")
        query = {"name": base64.b64encode(APP_NAME.encode()).decode()}
        if secure and token:
            query["token"] = token
        path = "/api/v2/channels/samsung.remote.control?" + urllib.parse.urlencode(query)
        ws = None
        try:
            ws = WebSocket(self.ip, 8002 if secure else 8001, path, secure)
            self._wait_until_allowed(ws)
        except TvError:
            if ws:
                ws.close()
            raise
        except OSError as error:
            if ws:
                ws.close()
            if isinstance(error, socket.timeout):
                raise TvError("Tivi không trả lời. Hãy bấm Cho phép (Allow) trên "
                              "màn hình tivi rồi thử lại.") from None
            raise TvError("Không kết nối được tới tivi: %s" % error) from None
        self.ws = ws

    def _wait_until_allowed(self, ws):
        deadline = time.monotonic() + ALLOW_TIMEOUT
        while True:
            message = json.loads(ws.receive(max(0.01, deadline - time.monotonic())))
            event = message.get("event")
            if event == "ms.channel.connect":
                token = (message.get("data") or {}).get("token")
                if token:
                    save_config(self.ip, token=str(token))
                return
            if event == "ms.channel.unauthorized":
                raise TvError(
                    "Tivi từ chối thiết bị này. Trên tivi vào Cài đặt > Chung > Quản lý "
                    "thiết bị ngoài > Quản lý kết nối thiết bị > Danh sách thiết bị, "
                    "cho phép \"%s\" rồi thử lại." % APP_NAME)
            if event == "ms.channel.timeOut":
                raise TvError("Hết thời gian chờ. Thử lại và bấm Cho phép trên tivi.")

    def send_key(self, key):
        if self.ws:
            try:
                self.ws.drain()
                self._send(key)
                return
            except (OSError, ConnectionLost):
                pass  # kết nối cũ đã hỏng, nối lại một lần
        self.connect()
        try:
            self._send(key)
        except OSError as error:
            self.close()
            raise TvError("Mất kết nối với tivi: %s" % error) from None

    def _send(self, key):
        self.ws.send(json.dumps({
            "method": "ms.remote.control",
            "params": {"Cmd": "Click", "DataOfCmd": key, "Option": "false",
                       "TypeOfRemote": "SendRemoteKey"},
        }))

    def turn_on(self):
        """Gửi gói Wake-on-LAN; tivi không xác nhận gói này."""
        mac = parse_mac(load_config().get(self.ip, {}).get("mac", ""))
        if not mac:
            raise TvError("Chưa biết địa chỉ MAC của tivi. Bật tivi bằng remote thường "
                          "rồi kết nối một lần, lần sau sẽ bật được từ đây.")
        packet = b"\xff" * 6 + mac * 16
        targets = {"255.255.255.255", self.ip.rsplit(".", 1)[0] + ".255"}
        sent = False
        with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
            sock.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
            for target in targets:
                try:
                    sock.sendto(packet, (target, 9))
                    sent = True
                except OSError:
                    pass
        if not sent:
            raise TvError("Không gửi được lệnh bật tivi. Kiểm tra kết nối mạng.")

    def close(self):
        if self.ws:
            self.ws.close()
            self.ws = None


def parse_mac(text):
    digits = re.sub(r"[:-]", "", str(text))
    if re.fullmatch(r"[0-9A-Fa-f]{12}", digits) and digits.strip("0"):
        return bytes.fromhex(digits)
    return None


# --- Cửa sổ remote -----------------------------------------------------------

LAYOUT = [
    [("Bật", "on"), ("Tắt", "power"), ("Nguồn vào", "source")],
    [("1", "1"), ("2", "2"), ("3", "3")],
    [("4", "4"), ("5", "5"), ("6", "6")],
    [("7", "7"), ("8", "8"), ("9", "9")],
    [("Menu", "menu"), ("0", "0"), ("Tắt tiếng", "mute")],
    [("Âm lượng +", "volup"), ("▲", "up"), ("Kênh +", "chup")],
    [("◀", "left"), ("OK", "ok"), ("▶", "right")],
    [("Âm lượng −", "voldown"), ("▼", "down"), ("Kênh −", "chdown")],
    [("Trở lại", "back"), ("Trang chủ", "home"), ("Thoát", "exit")],
    [("Phát", "play"), ("Tạm dừng", "pause"), ("Dừng", "stop")],
]
SHORTCUTS = {
    "<Up>": "up", "<Down>": "down", "<Left>": "left", "<Right>": "right",
    "<Return>": "ok", "<BackSpace>": "back", "<Escape>": "exit",
    "<Prior>": "chup", "<Next>": "chdown", "<Home>": "home",
}


class RemoteWindow:
    def __init__(self, ip):
        import tkinter as tk
        from tkinter import ttk

        self.jobs = queue.Queue()
        self.results = queue.Queue()
        self.root = tk.Tk()
        self.root.title("Remote tivi Samsung")
        self.root.resizable(False, False)
        frame = ttk.Frame(self.root, padding=12)
        frame.grid()

        ttk.Label(frame, text="IP tivi").grid(row=0, column=0, sticky="w")
        self.ip = tk.StringVar(value=ip)
        self.ip_entry = ttk.Entry(frame, textvariable=self.ip, width=16)
        self.ip_entry.grid(row=0, column=1, sticky="ew", padx=2)
        # "break" để phím Enter này không bị gửi tiếp thành phím OK của tivi.
        self.ip_entry.bind("<Return>", lambda event: self.press("connect") or "break")
        ttk.Button(frame, text="Kết nối", takefocus=False,
                   command=lambda: self.press("connect")).grid(row=0, column=2, sticky="ew", padx=2)
        for r, row in enumerate(LAYOUT, start=1):
            for c, (label, command) in enumerate(row):
                ttk.Button(frame, text=label, width=13, takefocus=False,
                           command=lambda name=command: self.press(name),
                           ).grid(row=r, column=c, padx=2, pady=2, ipady=5)
        self.status = tk.StringVar(value="Bấm Kết nối, rồi chọn Cho phép trên tivi.")
        ttk.Label(frame, textvariable=self.status, wraplength=320).grid(
            row=len(LAYOUT) + 1, column=0, columnspan=3, sticky="w", pady=(8, 0))

        for sequence, command in SHORTCUTS.items():
            self.root.bind(sequence, lambda event, name=command: self.shortcut(name))
        self.root.focus_set()
        threading.Thread(target=self.work, daemon=True).start()
        self.root.after(100, self.show_results)

    def shortcut(self, command):
        if self.root.focus_get() is not self.ip_entry:  # đang gõ IP thì không gửi phím
            self.press(command)

    def press(self, command):
        self.root.focus_set()
        # Tivi chậm trả lời thì bỏ bớt, tránh dồn hàng chục phím rồi chạy một lượt.
        if self.jobs.qsize() < 10:
            self.jobs.put((self.ip.get().strip(), command))
        if command == "connect":
            self.status.set("Đang kết nối. Nếu tivi hỏi, hãy chọn Cho phép.")

    def work(self):
        tv = None
        while True:
            ip, command = self.jobs.get()
            try:
                if tv is None or tv.ip != ip:
                    if tv:
                        tv.close()
                    tv = SamsungTv(check_ip(ip))
                self.results.put(run_command(tv, command))
            except TvError as error:
                self.results.put(str(error))
            except Exception as error:  # luồng này chết thì mọi nút đều hỏng
                self.results.put("Lỗi: %s" % error)

    def show_results(self):
        while not self.results.empty():
            self.status.set(self.results.get())
        self.root.after(100, self.show_results)


# --- Lệnh --------------------------------------------------------------------

def check_ip(text):
    try:
        socket.inet_pton(socket.AF_INET, text)
    except OSError:
        raise TvError("Địa chỉ IP không hợp lệ: %s" % text) from None
    return text


def run_command(tv, command):
    if command == "info":
        device = tv.info()
        fields = [("Tên", "name"), ("Model", "modelName"), ("Hệ điều hành", "OS"),
                  ("MAC", "wifiMac"), ("Trạng thái", "PowerState")]
        return "\n".join("%s: %s" % (label, device[key]) for label, key in fields if device.get(key))
    if command == "connect":
        tv.connect()
        return "Đã kết nối với tivi ở %s." % tv.ip
    if command == "on":
        tv.turn_on()
        return "Đã gửi lệnh bật tivi. Chờ khoảng 10 giây."
    tv.send_key(KEYS[command])
    return "Đã gửi: %s" % command


def main():
    commands = ["info", "connect", "on", *KEYS]
    parser = argparse.ArgumentParser(
        description="Điều khiển tivi Samsung qua mạng LAN. Không có lệnh thì mở cửa sổ remote.",
        epilog="Các lệnh: " + ", ".join(commands))
    parser.add_argument("--ip", default=DEFAULT_IP, help="IP của tivi (mặc định %(default)s)")
    parser.add_argument("commands", nargs="*", metavar="lệnh")
    args = parser.parse_args()
    unknown = [name for name in args.commands if name not in commands]
    if unknown:
        parser.error("không có lệnh: %s" % ", ".join(unknown))

    try:
        ip = check_ip(args.ip)
        if not args.commands:
            try:
                window = RemoteWindow(ip)
            except ImportError:
                raise TvError("Python này thiếu tkinter nên không mở được cửa sổ. "
                              "Hãy dùng lệnh, ví dụ: python samsung_remote.py volup") from None
            window.root.mainloop()
            return 0
        tv = SamsungTv(ip)
        try:
            for index, command in enumerate(args.commands):
                if index:
                    time.sleep(KEY_DELAY)
                print(run_command(tv, command), flush=True)
            time.sleep(KEY_DELAY)  # đóng quá sớm thì tivi có thể bỏ phím cuối
        finally:
            tv.close()
    except TvError as error:
        print(error, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    # Cửa sổ lệnh Windows có thể không dùng UTF-8; đừng để chữ Việt làm hỏng chương trình.
    for stream in (sys.stdout, sys.stderr):
        if stream is not None and hasattr(stream, "reconfigure"):
            stream.reconfigure(errors="replace")
    sys.exit(main())
