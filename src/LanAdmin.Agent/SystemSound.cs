using System.Runtime.InteropServices;

namespace LanAdmin.Agent;

/// <summary>Tắt/bật tiếng loa mặc định qua Core Audio.</summary>
internal static class SystemSound
{
    [ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E")]
    private class DeviceEnumerator { }

    [ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    private interface IDeviceEnumerator
    {
        void EnumAudioEndpoints();
        void GetDefaultAudioEndpoint(int dataFlow, int role, out IDevice device);
    }

    [ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    private interface IDevice
    {
        void Activate(ref Guid id, int context, IntPtr parameters, [MarshalAs(UnmanagedType.IUnknown)] out object instance);
    }

    [ComImport, Guid("5CDF2C82-841E-4546-9722-0CF74078229A"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    private interface IEndpointVolume
    {
        // Giữ đúng thứ tự trong bảng hàm của Windows; chỉ dùng SetMute.
        void RegisterControlChangeNotify();
        void UnregisterControlChangeNotify();
        void GetChannelCount();
        void SetMasterVolumeLevel();
        void SetMasterVolumeLevelScalar();
        void GetMasterVolumeLevel();
        void GetMasterVolumeLevelScalar();
        void SetChannelVolumeLevel();
        void SetChannelVolumeLevelScalar();
        void GetChannelVolumeLevel();
        void GetChannelVolumeLevelScalar();
        void SetMute([MarshalAs(UnmanagedType.Bool)] bool mute, ref Guid context);
    }

    public static void Mute(bool on)
    {
        try
        {
            var enumerator = (IDeviceEnumerator)new DeviceEnumerator();
            enumerator.GetDefaultAudioEndpoint(0 /* loa */, 1 /* đa phương tiện */, out var device);
            var id = typeof(IEndpointVolume).GUID;
            device.Activate(ref id, 23 /* mọi ngữ cảnh */, IntPtr.Zero, out var instance);
            var context = Guid.Empty;
            ((IEndpointVolume)instance).SetMute(on, ref context);
        }
        catch (COMException e) { throw new InvalidOperationException("Máy không có thiết bị âm thanh để tắt tiếng.", e); }
    }
}
