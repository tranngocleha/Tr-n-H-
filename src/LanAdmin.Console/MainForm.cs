using System.Net;
using LanAdmin.Core;

namespace LanAdmin.Console;

internal sealed partial class MainForm : Form
{
    private string _password;
    private readonly System.Windows.Forms.Timer _autoScan = new() { Interval = 5000 };
    private readonly MachineList _list = new();
    private bool _scanning;
    private static readonly string NetworkPath = Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "LanAdmin", "units.json");
    private Network _network = Network.Load(NetworkPath);
    private IPAddress[]? _direct;
    private IPAddress[] _resolved = []; // Địa chỉ DNS của các máy đã lưu đang vắng.
    private Move[] _moves = [];
    private readonly HashSet<Move> _ignored = [];
    private int _scans;

    /// <summary>Chạy một thao tác và báo lỗi ở dòng trạng thái.</summary>
    private async void Run(Func<Task> action)
    {
        try { await action(); }
        catch (Exception e) { _status.Text = e.Message; }
    }

    private void AddByAddress()
    {
        using var form = new Form
        {
            Text = "Thêm máy theo địa chỉ IP", ClientSize = new Size(320, 100), StartPosition = FormStartPosition.CenterParent,
            FormBorderStyle = FormBorderStyle.FixedDialog, MaximizeBox = false, MinimizeBox = false,
        };
        var box = new TextBox { Location = new Point(16, 16), Width = 288, PlaceholderText = "Ví dụ 192.168.1.20" };
        var ok = new Button { Text = "Thêm", Location = new Point(204, 56), Size = new Size(100, 30), DialogResult = DialogResult.OK };
        form.Controls.Add(box);
        form.Controls.Add(ok);
        form.AcceptButton = ok;
        if (form.ShowDialog(this) != DialogResult.OK || box.Text.Trim().Length == 0) return;
        var address = box.Text.Trim();
        SaveNetwork(Network.Create(_network.Units, [.. _network.Machines, address], _network.Names)
            with { Ignored = [.. _network.Ignored.Where(i => i != address)] });
    }

    private void AddMachines(string[] addresses) =>
        SaveNetwork(Network.Create(_network.Units, [.. _network.Machines, .. addresses], _network.Names)
            with { Ignored = [.. _network.Ignored.Except(addresses)] });

    private void EditUnits()
    {
        if (UnitsForm.Edit(this, _network) is { } network) SaveNetwork(network);
    }

    private void SaveNetwork(Network network)
    {
        var removedMachines = _network.Machines.Except(network.Machines).ToList();
        Store(network);
        foreach (var removed in removedMachines) _list.Remove(removed);
        UseNetwork(network);
        _ = ScanAsync(report: false);
    }

    private void Store(Network network)
    {
        _network = network;
        try { network.Save(NetworkPath); }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException) { _status.Text = $"Không lưu được: {e.Message}"; }
    }

    private void UseNetwork(Network network)
    {
        _network = network;
        _direct = network.Targets();
        foreach (var address in network.Machines) _list.AddManual(address, Ports.Control);
        _machines.SetNetwork(network);
        ShowMachines();
    }

    private async Task ScanAsync(bool report)
    {
        if (_scanning) return;
        _scanning = true;
        try
        {
            if (report) _status.Text = "Đang tìm...";
            var found = await Discovery.ScanAsync(TimeSpan.FromSeconds(2), direct: [.. _direct ?? [], .. _resolved]);
            if (IsDisposed) return;
            found = [.. found.Where(a => !_network.IsIgnored(a))];
            foreach (var (old, now) in _list.Update(found, DateTime.UtcNow)) _machines.Retick(old, now);
            ShowMachines();
            TrackNames(found);
            NotifyInstallRequests(found);
            NotifyFileAlerts(found);
            if (report) _status.Text = $"Tìm thấy {found.Count} máy.";
        }
        catch (System.Net.Sockets.SocketException e) { _status.Text = $"Không quét được mạng: {e.Message}"; }
        finally { _scanning = false; }
    }

    private void ShowMachines() => _machines.Update(_list.All);

    /// <summary>Ngừng giám sát trên bảng điều khiển. Agent trên máy đó vẫn còn cho tới khi được gỡ.</summary>
    private void RemoveMachines(List<DiscoveredAgent> targets)
    {
        var names = string.Join(", ", targets.Take(10).Select(a => a.Name)) + (targets.Count > 10 ? "..." : "");
        var answer = MessageBox.Show(this,
            $"Xóa {targets.Count} máy khỏi giám sát?\n{names}\n\nMáy sẽ không hiện lại khi quét; khôi phục trong mục Đơn vị. " +
            "Agent trên máy vẫn chạy: muốn dừng hẳn thì gỡ agent trên máy đó.",
            "Xóa thiết bị", MessageBoxButtons.YesNo, MessageBoxIcon.Question);
        if (answer != DialogResult.Yes) return;
        var network = _network.Remove(targets, [.. _list.All.Select(m => m.Agent)]);
        foreach (var agent in targets)
        {
            _list.Remove(agent.Address);
            _machines.Forget(agent.Address);
            _newAlerts.Remove(agent.Address);
        }
        SaveNetwork(network);
        _status.Text = $"Đã xóa {targets.Count} máy khỏi giám sát.";
    }

    /// <summary>Nhớ hostname của máy đã lưu, gợi ý khi máy đổi IP.</summary>
    private void TrackNames(IReadOnlyList<DiscoveredAgent> found)
    {
        if (_network.Learn(found) is { } learned) Store(learned);
        _moves = [.. _network.Moves(found).Where(m => !_ignored.Contains(m))];
        _machines.SetMoves(_moves.Length);
        // Máy vắng có thể ở mạng khác: hỏi DNS địa chỉ mới, khoảng 30 giây một lần.
        if (_scans++ % 6 == 0) _ = ResolveAsync(_network.Missing(found));
    }

    private async Task ResolveAsync(string[] names)
    {
        var results = await Task.WhenAll(names.Select(async name =>
        {
            try { return await Dns.GetHostAddressesAsync(name).WaitAsync(TimeSpan.FromSeconds(3)); }
            catch (Exception e) when (e is System.Net.Sockets.SocketException or TimeoutException or ArgumentException) { return []; }
        }));
        _resolved = [.. results.SelectMany(r => r)
            .Where(a => a.AddressFamily == System.Net.Sockets.AddressFamily.InterNetwork && !IPAddress.IsLoopback(a)).Distinct()];
    }

    private void ShowMoves()
    {
        var moves = _moves;
        if (moves.Length == 0) return;
        var lines = string.Join(Environment.NewLine, moves.Select(m => $"{m.Name}: {m.Old} đổi sang {m.New}"));
        var answer = MessageBox.Show(this, $"{lines}{Environment.NewLine}{Environment.NewLine}Cập nhật địa chỉ mới? Kết nối vẫn phải đúng mật khẩu agent.",
            "Máy đổi IP", MessageBoxButtons.YesNo, MessageBoxIcon.Question);
        _moves = [];
        _machines.SetMoves(0);
        if (answer != DialogResult.Yes)
        {
            foreach (var move in moves) _ignored.Add(move); // Không hỏi lại trong phiên này.
            return;
        }
        foreach (var move in moves) _machines.Retick(move.Old, move.New);
        SaveNetwork(_network.Apply(moves));
    }

    /// <summary>Báo khi một máy có cảnh báo gửi file mới hơn lần trước.</summary>
    private void NotifyFileAlerts(IReadOnlyList<DiscoveredAgent> found)
    {
        var fresh = found.Where(a => a.Alert > _alertStamps.GetValueOrDefault(a.Address)).ToList();
        if (fresh.Count == 0) return;
        foreach (var agent in fresh) _alertStamps[agent.Address] = agent.Alert;
        System.Media.SystemSounds.Exclamation.Play();
        _status.Text = $"Cảnh báo gửi file: {string.Join(", ", fresh.Select(a => a.Name))}. Mở thẻ Cảnh báo file để xem.";
        if (_alerts.Visible) _ = _alerts.ReloadAsync();
        else
        {
            foreach (var agent in fresh) _newAlerts.Add(agent.Address);
            _alertTab.Text = $"Cảnh báo file ({_newAlerts.Count})";
            _alertTab.Invalidate();
        }
    }

    /// <summary>Báo khi có tablet mới xin cài ứng dụng.</summary>
    private void NotifyInstallRequests(IReadOnlyList<DiscoveredAgent> found)
    {
        var waiting = found.Where(a => a.Waiting).ToList();
        var fresh = waiting.Where(a => !_waiting.Contains(a.Address)).ToList();
        var changed = !_waiting.SetEquals(waiting.Select(a => a.Address));
        _waiting = [.. waiting.Select(a => a.Address)];
        _installTab.Text = waiting.Count == 0 ? "Cài ứng dụng" : $"Cài ứng dụng ({waiting.Count})";
        _installTab.Invalidate();
        if (fresh.Count > 0)
        {
            System.Media.SystemSounds.Exclamation.Play();
            _status.Text = $"{string.Join(", ", fresh.Select(a => a.Name))} xin cài ứng dụng. Mở thẻ Cài ứng dụng để duyệt.";
        }
        if (changed && _installs.Visible) _ = _installs.ReloadAsync();
    }

    private List<DiscoveredAgent> Selected() => _machines.Targets();

    private Task<AgentClient> ConnectAsync(DiscoveredAgent agent)
    {
        var password = _password;
        return Task.Run(() => AgentClient.ConnectAsync(agent.Address, agent.Port, password));
    }

    private void Open(DiscoveredAgent agent)
    {
        var viewer = new ViewerForm(agent, _password);
        viewer.FormClosed += (_, _) => viewer.Dispose();
        viewer.Show(this);
    }

    private ContextMenuStrip TileMenu(DiscoveredAgent agent)
    {
        var menu = new ContextMenuStrip();
        List<DiscoveredAgent> one = [agent];
        menu.Items.Add("Xem và điều khiển", null, (_, _) => Open(agent));
        menu.Items.Add("Khóa máy", null, (_, _) => Run(() => SendAsync(Command.Lock, targets: one)));
        menu.Items.Add("Che đen màn hình", null, (_, _) => Run(() => SendAsync(Command.SetBlank, "1", one)));
        menu.Items.Add("Bỏ che màn hình", null, (_, _) => Run(() => SendAsync(Command.SetBlank, "0", one)));
        menu.Items.Add("Gửi tin nhắn...", null, (_, _) => Run(() => MessageAsync(one)));
        menu.Items.Add("Khởi động lại...", null, (_, _) => Run(() => RestartAsync(one)));
        menu.Items.Add("Xóa khỏi giám sát...", null, (_, _) => BeginInvoke(() => RemoveMachines(one)));
        menu.Closed += (_, _) => BeginInvoke(menu.Dispose);
        return menu;
    }

    private async Task<byte[]?> RequestAsync(DiscoveredAgent agent, Command command, string? text)
    {
        using var client = await ConnectAsync(agent);
        return await client.SendAsync(command, text);
    }

    /// <summary>Đổi một hạn chế, giữ nguyên các hạn chế khác của từng máy.</summary>
    private async Task Restrict(Func<Restrictions, Restrictions> change)
    {
        var targets = Selected();
        _status.Text = "Đang gửi...";
        var results = await Task.WhenAll(targets.Select(async agent =>
        {
            try
            {
                using var client = await ConnectAsync(agent with { Port = Ports.Blocker });
                var current = System.Text.Json.JsonSerializer.Deserialize<Restrictions>(await client.SendAsync(Command.GetRestrictions)) ?? new();
                await client.SendAsync(Command.SetRestrictions, System.Text.Json.JsonSerializer.Serialize(change(current)));
                return null;
            }
            catch (Exception e) when (e is System.Net.Sockets.SocketException or OperationCanceledException)
            {
                return $"{agent.Name}: máy Windows cần \"Cài cố định\" bằng bản agent mới.";
            }
            catch (Exception e) { return $"{agent.Name}: {e.Message}"; }
        }));
        Report(targets.Count, results);
    }

    private async Task ShowRestrictionsAsync()
    {
        var agent = Selected()[0];
        var data = await RequestAsync(agent with { Port = Ports.Blocker }, Command.GetRestrictions, null);
        var r = System.Text.Json.JsonSerializer.Deserialize<Restrictions>(data) ?? new();
        string State(bool blocked) => blocked ? "đang khóa" : "cho phép";
        MessageBox.Show($"USB: {State(r.Usb)}\nCD/DVD: {State(r.Cd)}\nIn: {State(r.Print)}\nInternet: {State(r.Internet)}", agent.Name);
    }

    private void Report(int total, string?[] results)
    {
        var errors = results.OfType<string>().ToList();
        _status.Text = $"Thành công {total - errors.Count}/{total} máy.";
        if (errors.Count > 0) MessageBox.Show(string.Join(Environment.NewLine, errors), "Lỗi");
    }

    private async Task<ActivityEntry[]> LoadActivityAsync(DiscoveredAgent agent, DateOnly day)
    {
        var data = await RequestAsync(agent, Command.GetActivity, ActivityLog.Format(day));
        return System.Text.Json.JsonSerializer.Deserialize<ActivityEntry[]>(data ?? "[]"u8) ?? [];
    }

    private async Task SendAsync(Command command, string? text = null, List<DiscoveredAgent>? targets = null)
    {
        targets ??= Selected();
        _status.Text = "Đang gửi...";
        var results = await Task.WhenAll(targets.Select(async agent =>
        {
            try
            {
                using var client = await ConnectAsync(agent);
                await client.SendAsync(command, text);
                return null;
            }
            catch (Exception e) { return $"{agent.Name}: {e.Message}"; }
        }));
        Report(targets.Count, results);
    }

    private Task RestartAsync() => RestartAsync(Selected());

    private Task RestartAsync(List<DiscoveredAgent> targets)
    {
        return RestartForm.Ask(this, targets.Count) is { } seconds
            ? SendAsync(Command.Restart, seconds.ToString(), targets)
            : Task.CompletedTask;
    }

    private void ChangePassword()
    {
        if (LoginForm.Change(this) is not { } password) return;
        _password = password;
        _screens.Reset();
        _status.Text = "Đã đổi mật khẩu bảng điều khiển. Mật khẩu trên các máy được quản lý không đổi.";
    }

    private Task ConfirmAndSendAsync(Command command, string verb)
    {
        var targets = Selected();
        var answer = MessageBox.Show($"{verb} {targets.Count} máy đã chọn?", "Xác nhận", MessageBoxButtons.YesNo, MessageBoxIcon.Warning);
        return answer == DialogResult.Yes ? SendAsync(command, targets: targets) : Task.CompletedTask;
    }

    private async Task SendFilesAsync()
    {
        var targets = Selected();
        using var dialog = new OpenFileDialog { Multiselect = true, Title = $"Chọn file gửi tới {targets.Count} máy" };
        if (dialog.ShowDialog(this) != DialogResult.OK) return;
        var files = dialog.FileNames;
        if (files.Any(f => new FileInfo(f).Length > FileTransfer.MaxSize))
            throw new InvalidOperationException("Mỗi file tối đa 2 GB.");

        var total = files.Sum(f => new FileInfo(f).Length) * targets.Count;
        var sent = new long[targets.Count];
        var done = 0;
        void Show() => _status.Text = $"Đang gửi: {(total == 0 ? 100 : sent.Sum() * 100 / total)}% ({done}/{targets.Count} máy xong)";
        Show();

        using var slots = new SemaphoreSlim(5); // Gửi song song vừa phải để không nghẽn mạng.
        var results = await Task.WhenAll(targets.Select(async (agent, index) =>
        {
            await slots.WaitAsync();
            try
            {
                using var client = await ConnectAsync(agent);
                long finished = 0;
                foreach (var file in files)
                {
                    var before = finished;
                    await client.SendFileAsync(file, new Progress<long>(bytes => { sent[index] = Math.Max(sent[index], before + bytes); Show(); }));
                    finished += new FileInfo(file).Length;
                }
                return null;
            }
            catch (Exception e) { return $"{agent.Name}: {e.Message}"; }
            finally { done++; slots.Release(); }
        }));

        var errors = results.OfType<string>().ToList();
        var summary = $"Đã gửi {files.Length} file tới {targets.Count - errors.Count}/{targets.Count} máy.";
        _status.Text = summary;
        // Progress<T> có thể báo muộn; đặt lại dòng trạng thái sau khi chúng chạy xong.
        BeginInvoke(() => _status.Text = summary);
        if (errors.Count > 0) MessageBox.Show(string.Join(Environment.NewLine, errors), "Lỗi");
    }

    private Task MessageAsync() => MessageAsync(Selected());

    private Task MessageAsync(List<DiscoveredAgent> targets)
    {
        using var form = new Form { Text = "Gửi tin nhắn", ClientSize = new Size(420, 180), StartPosition = FormStartPosition.CenterParent };
        var box = new TextBox { Multiline = true, Dock = DockStyle.Fill, MaxLength = 1000 };
        var send = new Button { Text = "Gửi", Dock = DockStyle.Bottom, Height = 34, DialogResult = DialogResult.OK };
        form.Controls.Add(box);
        form.Controls.Add(send);
        return form.ShowDialog(this) == DialogResult.OK ? SendAsync(Command.Message, box.Text, targets) : Task.CompletedTask;
    }

    private async Task InfoAsync()
    {
        var agent = Selected()[0];
        using var client = await ConnectAsync(agent);
        var data = await client.SendAsync(Command.GetInfo);
        MessageBox.Show(System.Text.Encoding.UTF8.GetString(data ?? []), agent.Name);
    }

    /// <summary>Lấy danh sách của máy đầu tiên để sửa, rồi áp cho mọi máy đang chọn.</summary>
    private async Task BlockAsync()
    {
        var targets = Selected().Select(a => a with { Port = Ports.Blocker }).ToList();
        _status.Text = $"Đang đọc danh sách chặn của {targets[0].Name}...";
        BlockList current;
        try
        {
            using var client = await ConnectAsync(targets[0]);
            current = System.Text.Json.JsonSerializer.Deserialize<BlockList>(await client.SendAsync(Command.GetBlocks)) ?? BlockList.Empty;
        }
        catch (Exception e) when (e is System.Net.Sockets.SocketException or OperationCanceledException)
        {
            throw new InvalidOperationException($"{targets[0].Name}: chưa bật chức năng chặn. Máy Windows cần \"Cài cố định\" bằng bản agent mới; tablet cần mở LanAdmin Agent.");
        }
        _status.Text = "";
        if (BlockForm.Edit(this, current, targets.Count) is { } blocks)
            await SendAsync(Command.SetBlocks, System.Text.Json.JsonSerializer.Serialize(blocks), targets);
    }

    protected override void OnFormClosed(FormClosedEventArgs e)
    {
        _autoScan.Stop();
        base.OnFormClosed(e);
    }
}
