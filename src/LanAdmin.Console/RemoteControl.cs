using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Bắt chuột trên ô ảnh và bàn phím của cửa sổ, gom lại rồi gửi sang agent.</summary>
internal sealed class RemoteControl : IMessageFilter, IDisposable
{
    private const int WmKeyDown = 0x100, WmKeyUp = 0x101, WmSysKeyDown = 0x104, WmSysKeyUp = 0x105;
    private const int VkProcessKey = 0xE5, VkPacket = 0xE7;

    private readonly Form _form;
    private readonly PictureBox _screen;
    private readonly Func<AgentClient?> _client;
    private readonly Action<string> _report;
    private readonly List<InputEvent> _pending = [];
    private readonly HeldInputs _held = new();
    private bool _sending;
    private bool _enabled;

    public RemoteControl(Form form, PictureBox screen, Func<AgentClient?> client, Action<string> report)
    {
        (_form, _screen, _client, _report) = (form, screen, client, report);
        screen.MouseMove += (_, e) => Mouse(InputKind.MouseMove, e);
        screen.MouseDown += (_, e) => Mouse(InputKind.MouseDown, e);
        screen.MouseUp += (_, e) => Mouse(InputKind.MouseUp, e);
        screen.MouseWheel += (_, e) => Mouse(InputKind.MouseWheel, e);
        screen.MouseEnter += (_, _) => { if (_enabled) screen.Focus(); }; // Để nhận được con lăn.
        form.Deactivate += (_, _) => ReleaseAll();
        Application.AddMessageFilter(this);
    }

    public bool Enabled
    {
        get => _enabled;
        set
        {
            if (_enabled && !value) ReleaseAll();
            _enabled = value;
        }
    }

    /// <summary>Bỏ mọi thứ đang chờ khi ngắt kết nối; agent tự nhả phím đang giữ.</summary>
    public void Reset()
    {
        _enabled = false;
        _pending.Clear();
        _held.ReleaseAll();
    }

    public bool PreFilterMessage(ref Message m)
    {
        if (m.Msg is not (WmKeyDown or WmKeyUp or WmSysKeyDown or WmSysKeyUp)) return false;
        if (!_enabled || _client() == null || Form.ActiveForm != _form) return false;

        var code = (int)m.WParam;
        // Ký tự do bộ gõ trên máy này tạo ra không chuyển được; hãy gõ bằng bộ gõ của máy kia.
        if (code is VkProcessKey or VkPacket or <= 0 or >= 255) return true;
        var kind = m.Msg is WmKeyDown or WmSysKeyDown ? InputKind.KeyDown : InputKind.KeyUp;
        var extended = ((long)m.LParam & (1L << 24)) != 0;
        Queue(new InputEvent(kind, Code: code, Extended: extended));
        return true;
    }

    private void Mouse(InputKind kind, MouseEventArgs e)
    {
        if (!_enabled || _screen.Image is not { } image) return;
        var inside = ScreenMap.TryMap(_screen.ClientSize.Width, _screen.ClientSize.Height, image.Width, image.Height, e.X, e.Y, out var x, out var y);
        // Kéo ra ngoài ảnh rồi thả vẫn phải gửi MouseUp.
        if (!inside && kind != InputKind.MouseUp && !(kind == InputKind.MouseMove && e.Button != MouseButtons.None)) return;

        var code = 0;
        if (kind == InputKind.MouseWheel) code = e.Delta;
        else if (kind != InputKind.MouseMove)
        {
            if (e.Button == MouseButtons.Left) code = (int)MouseKey.Left;
            else if (e.Button == MouseButtons.Right) code = (int)MouseKey.Right;
            else if (e.Button == MouseButtons.Middle) code = (int)MouseKey.Middle;
            else return;
        }
        Queue(new InputEvent(kind, x, y, code));
    }

    private void ReleaseAll()
    {
        foreach (var up in _held.ReleaseAll()) Queue(up);
    }

    private void Queue(InputEvent input)
    {
        _held.Track(input);
        // Chỉ cần vị trí chuột mới nhất.
        if (input.Kind == InputKind.MouseMove && _pending.Count > 0 && _pending[^1].Kind == InputKind.MouseMove)
            _pending[^1] = input;
        else
            _pending.Add(input);
        _ = PumpAsync();
    }

    private async Task PumpAsync()
    {
        if (_sending) return;
        _sending = true;
        try
        {
            while (_pending.Count > 0 && _client() is { } client)
            {
                var batch = _pending.Take(InputEvent.MaxBatch).ToList();
                _pending.RemoveRange(0, batch.Count);
                try { await client.SendInputAsync(batch); }
                catch (Exception e)
                {
                    if (client == _client()) _report(e.Message);
                    _pending.Clear();
                }
            }
        }
        finally { _sending = false; }
    }

    public void Dispose() => Application.RemoveMessageFilter(this);
}
