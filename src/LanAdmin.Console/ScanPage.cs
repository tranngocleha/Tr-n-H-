using System.DirectoryServices;
using System.Net;
using System.Net.Sockets;
using System.Runtime.InteropServices;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Quét dải IP, lấy danh sách máy từ Active Directory, rồi đưa máy vào danh sách quản lý.</summary>
internal sealed class ScanPage : Panel
{
    private sealed record Row(string Name, string Address, string State, string Mac, string Os, string Ou, bool Agent);

    private readonly ComboBox _range = new() { Width = 230, Margin = new Padding(3, 8, 6, 0) };
    private readonly TextBox _server = new() { Width = 150, PlaceholderText = "DC (trống = domain hiện tại)" };
    private readonly TextBox _user = new() { Width = 130, PlaceholderText = "Tài khoản (tùy chọn)" };
    private readonly TextBox _password = new() { Width = 110, PlaceholderText = "Mật khẩu", UseSystemPasswordChar = true };
    private readonly ListView _table = Ui.Table(("Tên máy", 210), ("IP", 120), ("Trạng thái", 150), ("MAC", 140), ("Hệ điều hành", 190), ("OU trong AD", 250));
    private readonly Label _note = new() { Dock = DockStyle.Bottom, Height = 44, ForeColor = Theme.Muted, Padding = new Padding(8, 4, 8, 0) };
    private readonly Func<IEnumerable<string>> _ranges;
    private readonly Action<string[]> _add;
    private readonly List<Control> _actions = [];
    private List<Row> _rows = [];

    public ScanPage(Func<IEnumerable<string>> ranges, Action<string[]> add)
    {
        (_ranges, _add) = (ranges, add);
        BackColor = Theme.Surface;
        _note.Text = "Trạng thái \"Có agent\" mới điều khiển được. MAC chỉ lấy được với máy cùng mạng. Mật khẩu AD không được lưu.";
        _table.CheckBoxes = true;

        var scan = Ui.Bar();
        scan.Controls.Add(new Label { Text = "Dải IP", AutoSize = true, Margin = new Padding(6, 11, 4, 0) });
        scan.Controls.Add(_range);
        Add(scan, Ui.Button("Quét IP", async () => await ScanAsync(), Theme.Kind.Primary, 100));
        Add(scan, Ui.Button("Thêm máy đã tick vào danh sách", AddChecked, width: 250));

        var directory = Ui.Bar();
        foreach (var box in new[] { _server, _user, _password })
        {
            box.Margin = new Padding(3, 8, 3, 0);
            directory.Controls.Add(box);
        }
        Add(directory, Ui.Button("Lấy máy từ AD", async () => await LoadDirectoryAsync(), width: 140));

        Controls.Add(_table);
        Controls.Add(directory);
        Controls.Add(scan);
        Controls.Add(_note);
        VisibleChanged += (_, _) => { if (Visible) FillRanges(); };
    }

    private void Add(Control bar, Control button)
    {
        bar.Controls.Add(button);
        _actions.Add(button);
    }

    private void Busy(bool busy)
    {
        foreach (var control in _actions) control.Enabled = !busy;
    }

    /// <summary>Gợi ý dải của các đơn vị và của card mạng trên máy này.</summary>
    private void FillRanges()
    {
        var text = _range.Text;
        var local = Dns.GetHostAddresses(Dns.GetHostName())
            .Where(a => a.AddressFamily == AddressFamily.InterNetwork && !IPAddress.IsLoopback(a))
            .Select(a => a.GetAddressBytes()).Select(b => $"{b[0]}.{b[1]}.{b[2]}.0/24");
        _range.Items.Clear();
        _range.Items.AddRange([.. _ranges().Concat(local).Distinct()]);
        _range.Text = text.Length > 0 ? text : _range.Items.Count > 0 ? (string)_range.Items[0]! : "";
    }

    private async Task ScanAsync()
    {
        try
        {
            var targets = NetworkScan.Addresses(_range.Text);
            Busy(true);
            var progress = new Progress<int>(done => { if (done < targets.Length) _note.Text = $"Đang quét {done}/{targets.Length}..."; });
            var found = await NetworkScan.RunAsync(targets, progress);
            var rows = await Task.Run(() => found.Select(r => new Row(r.Name, r.Address,
                r.Agent ? "Có agent" : "Chưa có agent", MacOf(r.Address), r.Windows ? "Windows (mở cổng 445)" : "", "", r.Agent)).ToList());
            Show(rows, $"Quét {targets.Length} địa chỉ: {rows.Count} máy phản hồi, {rows.Count(r => r.Agent)} máy có agent.");
        }
        catch (ArgumentException e) { _note.Text = e.Message; }
        finally { Busy(false); }
    }

    private async Task LoadDirectoryAsync()
    {
        var (server, user, password) = (_server.Text.Trim(), _user.Text.Trim(), _password.Text);
        Busy(true);
        _note.Text = "Đang đọc Active Directory...";
        try
        {
            var computers = await Task.Run(() => Computers(server, user, password));
            using var slots = new SemaphoreSlim(16);
            var done = 0;
            var rows = await Task.WhenAll(computers.Select(async computer =>
            {
                await slots.WaitAsync();
                try
                {
                    var address = await ResolveAsync(computer.Host);
                    var scan = address == null ? null : (await NetworkScan.RunAsync([address])).FirstOrDefault();
                    var state = address == null ? "Không phân giải được tên" : scan == null ? "Không phản hồi" : scan.Agent ? "Có agent" : "Chưa có agent";
                    var mac = scan == null ? "" : await Task.Run(() => MacOf(scan.Address));
                    _note.Text = $"Đang kiểm tra {++done}/{computers.Count}...";
                    return new Row(computer.Name, address?.ToString() ?? "", state, mac, computer.Os, computer.Ou, scan?.Agent == true);
                }
                finally { slots.Release(); }
            }));
            Show([.. rows.OrderBy(r => r.Ou).ThenBy(r => r.Name)],
                $"Active Directory có {rows.Length} máy tính đang bật tài khoản, {rows.Count(r => r.Agent)} máy có agent.");
        }
        catch (Exception e) when (e is COMException or InvalidOperationException or UnauthorizedAccessException or NotSupportedException or ArgumentException)
        {
            _note.Text = $"Không đọc được Active Directory: {e.Message}";
        }
        finally { Busy(false); }
    }

    private static List<(string Name, string Host, string Os, string Ou)> Computers(string server, string user, string password)
    {
        // Secure + Signing + Sealing: mật khẩu và dữ liệu không đi dạng rõ trên mạng.
        const AuthenticationTypes Secure = AuthenticationTypes.Secure | AuthenticationTypes.Signing | AuthenticationTypes.Sealing;
        var prefix = "LDAP://" + (server.Length == 0 ? "" : server + "/");
        var name = user.Length == 0 ? null : user;
        var secret = user.Length == 0 ? null : password;
        using var info = new DirectoryEntry(prefix + "RootDSE", name, secret, Secure);
        var domain = info.Properties["defaultNamingContext"].Value as string
            ?? throw new InvalidOperationException("Không tìm thấy domain.");
        using var root = new DirectoryEntry(prefix + domain, name, secret, Secure);
        using var search = new DirectorySearcher(root,
            "(&(objectCategory=computer)(!(userAccountControl:1.2.840.113556.1.4.803:=2)))", // Bỏ tài khoản đã vô hiệu.
            ["name", "dNSHostName", "operatingSystem", "distinguishedName"]) { PageSize = 500 };
        using var results = search.FindAll();
        return [.. results.Cast<SearchResult>().Select(r =>
        {
            string Value(string key) => r.Properties[key] is { Count: > 0 } values ? values[0]?.ToString() ?? "" : "";
            var computer = Value("name");
            var host = Value("dNSHostName");
            return (computer, host.Length > 0 ? host : computer, Value("operatingSystem"), DirectoryNames.OuOf(Value("distinguishedName")));
        })];
    }

    private static async Task<IPAddress?> ResolveAsync(string host)
    {
        try
        {
            var addresses = await Dns.GetHostAddressesAsync(host).WaitAsync(TimeSpan.FromSeconds(3));
            return addresses.FirstOrDefault(a => a.AddressFamily == AddressFamily.InterNetwork);
        }
        catch (Exception e) when (e is SocketException or TimeoutException or ArgumentException) { return null; }
    }

    [DllImport("iphlpapi.dll")]
    private static extern int SendARP(uint destination, uint source, byte[] mac, ref int length);

    private static string MacOf(string address)
    {
        var mac = new byte[6];
        var length = mac.Length;
        var destination = BitConverter.ToUInt32(IPAddress.Parse(address).GetAddressBytes());
        return SendARP(destination, 0, mac, ref length) == 0 && length == 6 ? Convert.ToHexString(mac).Chunk(2).Select(c => new string(c)).Aggregate((a, b) => $"{a}-{b}") : "";
    }

    private void Show(List<Row> rows, string summary)
    {
        _rows = rows;
        _table.BeginUpdate();
        _table.Items.Clear();
        _table.Items.AddRange([.. rows.Select(r => new ListViewItem([r.Name.Length > 0 ? r.Name : r.Address, r.Address, r.State, r.Mac, r.Os, r.Ou])
            { Tag = r, Checked = r.Agent, ForeColor = r.Agent ? Theme.Text : Theme.Muted })]);
        _table.EndUpdate();
        _note.Text = summary;
    }

    private void AddChecked()
    {
        var addresses = _table.CheckedItems.Cast<ListViewItem>().Select(i => ((Row)i.Tag!).Address).Where(a => a.Length > 0).Distinct().ToArray();
        if (addresses.Length == 0) { _note.Text = "Hãy tick máy cần thêm."; return; }
        _add(addresses);
        _note.Text = $"Đã thêm {addresses.Length} máy vào danh sách quản lý.";
    }
}
