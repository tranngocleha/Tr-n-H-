using System.ComponentModel;
using System.Runtime.InteropServices;
using LanAdmin.Core;

namespace LanAdmin.Agent;

/// <summary>Giả lập chuột và bàn phím bằng SendInput.</summary>
internal static class InputSender
{
    private const uint Move = 0x0001, LeftDown = 0x0002, LeftUp = 0x0004, RightDown = 0x0008, RightUp = 0x0010,
        MiddleDown = 0x0020, MiddleUp = 0x0040, Wheel = 0x0800, VirtualDesk = 0x4000, Absolute = 0x8000;
    private const uint KeyExtended = 0x0001, KeyReleased = 0x0002;

    [StructLayout(LayoutKind.Sequential)]
    private struct MouseInput { public int X, Y, MouseData; public uint Flags, Time; public nint Extra; }

    [StructLayout(LayoutKind.Sequential)]
    private struct KeyboardInput { public ushort Vk, Scan; public uint Flags, Time; public nint Extra; }

    [StructLayout(LayoutKind.Explicit)]
    private struct InputUnion
    {
        [FieldOffset(0)] public MouseInput Mouse;
        [FieldOffset(0)] public KeyboardInput Keyboard;
    }

    [StructLayout(LayoutKind.Sequential)]
    private struct Input { public uint Type; public InputUnion Data; }

    [DllImport("user32.dll", SetLastError = true)]
    private static extern uint SendInput(uint count, Input[] inputs, int size);

    [DllImport("user32.dll")]
    private static extern uint MapVirtualKey(uint code, uint mapType);

    public static void Send(IReadOnlyList<InputEvent> events)
    {
        if (events.Count == 0) return;
        var inputs = events.Select(Convert).ToArray();
        if (SendInput((uint)inputs.Length, inputs, Marshal.SizeOf<Input>()) != inputs.Length)
            throw new InvalidOperationException($"Windows chặn thao tác: {new Win32Exception().Message}");
    }

    private static Input Convert(InputEvent e)
    {
        if (e.Kind is InputKind.KeyDown or InputKind.KeyUp)
        {
            var flags = (e.Extended ? KeyExtended : 0) | (e.Kind == InputKind.KeyUp ? KeyReleased : 0);
            return new Input
            {
                Type = 1,
                Data = new InputUnion { Keyboard = new KeyboardInput { Vk = (ushort)e.Code, Scan = (ushort)MapVirtualKey((uint)e.Code, 0), Flags = flags } },
            };
        }

        var mouse = new MouseInput { X = e.X, Y = e.Y, Flags = Move | Absolute | VirtualDesk };
        var down = e.Kind == InputKind.MouseDown;
        if (e.Kind is InputKind.MouseDown or InputKind.MouseUp)
        {
            mouse.Flags |= (MouseKey)e.Code switch
            {
                MouseKey.Right => down ? RightDown : RightUp,
                MouseKey.Middle => down ? MiddleDown : MiddleUp,
                _ => down ? LeftDown : LeftUp,
            };
        }
        else if (e.Kind == InputKind.MouseWheel)
        {
            mouse.Flags |= Wheel;
            mouse.MouseData = e.Code;
        }
        return new Input { Type = 0, Data = new InputUnion { Mouse = mouse } };
    }
}
