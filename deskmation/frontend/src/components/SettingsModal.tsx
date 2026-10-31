import React, { useState, useEffect } from 'react';
import { X, Settings, Power, Minimize2, Bell, Monitor, Check } from 'lucide-react';

interface SettingsModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export const SettingsModal: React.FC<SettingsModalProps> = ({ isOpen, onClose }) => {
  const [autoStart, setAutoStart] = useState<boolean>(false);
  const [loading, setLoading] = useState<boolean>(false);
  const [notifSent, setNotifSent] = useState<boolean>(false);

  useEffect(() => {
    if (isOpen) {
      if ((window as any).go?.main?.App?.IsAutoStartEnabled) {
        (window as any).go.main.App.IsAutoStartEnabled().then((enabled: boolean) => {
          setAutoStart(!!enabled);
        });
      }
    }
  }, [isOpen]);

  if (!isOpen) return null;

  const handleToggleAutoStart = async () => {
    setLoading(true);
    try {
      const nextVal = !autoStart;
      if ((window as any).go?.main?.App?.SetAutoStart) {
        await (window as any).go.main.App.SetAutoStart(nextVal);
        setAutoStart(nextVal);
      }
    } catch (err) {
      console.error('Lỗi thiết lập auto-start:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleTestNotification = async () => {
    try {
      if ((window as any).go?.main?.App?.Notify) {
        await (window as any).go.main.App.Notify(
          'Deskmation Automation',
          'Hệ thống thông báo Desktop đang hoạt động bình thường!'
        );
        setNotifSent(true);
        setTimeout(() => setNotifSent(false), 2500);
      }
    } catch (err) {
      console.error('Lỗi gửi thông báo:', err);
    }
  };

  const handleHideWindow = () => {
    if ((window as any).go?.main?.App?.HideWindow) {
      (window as any).go.main.App.HideWindow();
    }
  };

  const handleQuitApp = () => {
    if (window.confirm('Bạn có chắc chắn muốn thoát Deskmation hoàn toàn? Các tiến trình Webhook và Cron sẽ dừng lại.')) {
      if ((window as any).go?.main?.App?.QuitApp) {
        (window as any).go.main.App.QuitApp();
      }
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4">
      <div className="bg-slate-900 border border-slate-800 rounded-xl shadow-2xl max-w-md w-full overflow-hidden flex flex-col">
        {/* Modal Header */}
        <div className="px-5 py-4 border-b border-slate-800 flex items-center justify-between bg-slate-950/50">
          <div className="flex items-center gap-2 text-slate-100 font-semibold text-sm">
            <Settings className="w-4 h-4 text-sky-400" />
            <span>Cài đặt Ứng dụng & Vận hành</span>
          </div>
          <button
            onClick={onClose}
            className="text-slate-400 hover:text-white p-1 rounded-lg hover:bg-slate-800 transition-colors"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Modal Body */}
        <div className="p-5 flex flex-col gap-5 text-xs text-slate-300">
          {/* Section: Auto-start */}
          <div className="flex items-center justify-between p-3.5 bg-slate-950/60 border border-slate-800/80 rounded-lg">
            <div className="flex items-start gap-3">
              <Monitor className="w-4 h-4 text-indigo-400 mt-0.5" />
              <div className="flex flex-col gap-0.5">
                <span className="font-semibold text-slate-200">Khởi động cùng máy tính</span>
                <span className="text-slate-400 text-[11px] leading-relaxed">
                  Tự khởi động ngầm cùng hệ điều hành để chạy sẵn Cron và Webhook.
                </span>
              </div>
            </div>
            <button
              onClick={handleToggleAutoStart}
              disabled={loading}
              className={`relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                autoStart ? 'bg-indigo-600' : 'bg-slate-700'
              }`}
            >
              <span
                className={`pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow-lg ring-0 transition duration-200 ease-in-out ${
                  autoStart ? 'translate-x-4' : 'translate-x-0'
                }`}
              />
            </button>
          </div>

          {/* Section: Notifications */}
          <div className="flex items-center justify-between p-3.5 bg-slate-950/60 border border-slate-800/80 rounded-lg">
            <div className="flex items-start gap-3">
              <Bell className="w-4 h-4 text-amber-400 mt-0.5" />
              <div className="flex flex-col gap-0.5">
                <span className="font-semibold text-slate-200">Thông báo Desktop</span>
                <span className="text-slate-400 text-[11px]">
                  Báo tin khi workflow chạy ngầm (Webhook/Cron) hoàn tất hoặc gặp lỗi.
                </span>
              </div>
            </div>
            <button
              onClick={handleTestNotification}
              className="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 text-slate-200 font-medium border border-slate-700 transition-colors shrink-0 flex items-center gap-1"
            >
              {notifSent ? (
                <>
                  <Check className="w-3 h-3 text-emerald-400" />
                  <span className="text-emerald-400">Đã gửi</span>
                </>
              ) : (
                <span>Test</span>
              )}
            </button>
          </div>

          {/* Section: Background Behavior */}
          <div className="flex flex-col gap-2 p-3.5 bg-slate-950/60 border border-slate-800/80 rounded-lg">
            <div className="flex items-center gap-2 font-semibold text-slate-200">
              <Minimize2 className="w-4 h-4 text-emerald-400" />
              <span>Chạy ngầm (Background Service)</span>
            </div>
            <p className="text-slate-400 text-[11px] leading-relaxed">
              Khi đóng cửa sổ (X), Deskmation sẽ tiếp tục duy trì cổng Webhook (:5679) và bộ lập lịch Cron.
              Mở lại ứng dụng bất cứ lúc nào từ biểu tượng desktop mà không lo trùng lặp phiên chạy.
            </p>
            <div className="flex items-center gap-2 mt-1">
              <button
                onClick={handleHideWindow}
                className="flex-1 py-1.5 px-3 rounded bg-slate-800 hover:bg-slate-700 text-slate-200 font-medium border border-slate-700 transition-colors flex items-center justify-center gap-1.5"
              >
                <Minimize2 className="w-3.5 h-3.5 text-emerald-400" />
                <span>Ẩn xuống chạy ngầm</span>
              </button>
            </div>
          </div>
        </div>

        {/* Modal Footer */}
        <div className="px-5 py-3 border-t border-slate-800 bg-slate-950/50 flex items-center justify-between">
          <button
            onClick={handleQuitApp}
            className="flex items-center gap-1.5 text-xs text-rose-400 hover:text-rose-300 font-medium px-2 py-1 rounded hover:bg-rose-500/10 transition-colors"
          >
            <Power className="w-3.5 h-3.5" />
            <span>Thoát hoàn toàn ứng dụng</span>
          </button>
          <button
            onClick={onClose}
            className="px-4 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-white font-medium text-xs shadow-sm transition-colors"
          >
            Đóng
          </button>
        </div>
      </div>
    </div>
  );
};
