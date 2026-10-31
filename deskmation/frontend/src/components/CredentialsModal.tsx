import React, { useState, useEffect } from 'react';
import { X, Key, Plus, Trash2, ShieldCheck, Check, Edit2 } from 'lucide-react';
import { CredentialSummary, Credential, CredentialTypeDescriptor } from '../types/workflow';

interface CredentialsModalProps {
  isOpen: boolean;
  onClose: () => void;
  onCredentialsChange?: () => void;
}

export const CredentialsModal: React.FC<CredentialsModalProps> = ({
  isOpen,
  onClose,
  onCredentialsChange,
}) => {
  const [credentials, setCredentials] = useState<CredentialSummary[]>([]);
  const [types, setTypes] = useState<CredentialTypeDescriptor[]>([]);
  const [editingCred, setEditingCred] = useState<Credential | null>(null);
  const [loading, setLoading] = useState(false);
  const [statusMsg, setStatusMsg] = useState('');

  // Tải danh sách credentials và các loại types từ backend Go
  const loadData = async () => {
    try {
      if ((window as any).go?.main?.App?.GetCredentialTypes) {
        const tList = await (window as any).go.main.App.GetCredentialTypes();
        setTypes(tList || []);
      } else {
        // Fallback demo cho browser
        setTypes([
          {
            type: 'httpBearerAuth',
            displayName: 'Bearer Token (JWT / API Token)',
            description: 'Xác thực qua header Authorization: Bearer <token>',
            properties: [
              { name: 'token', displayName: 'Bearer Token', type: 'string', required: true },
            ],
          },
          {
            type: 'httpHeaderAuth',
            displayName: 'Header Auth (Custom API Key)',
            description: 'Xác thực qua header tùy chỉnh',
            properties: [
              { name: 'name', displayName: 'Header Name', type: 'string', default: 'X-API-KEY', required: true },
              { name: 'value', displayName: 'Header Value', type: 'string', required: true },
            ],
          },
        ]);
      }

      if ((window as any).go?.main?.App?.ListCredentials) {
        const cList = await (window as any).go.main.App.ListCredentials();
        setCredentials(cList || []);
      }
    } catch (err) {
      console.error('Failed to load credentials:', err);
    }
  };

  useEffect(() => {
    if (isOpen) {
      loadData();
      setEditingCred(null);
      setStatusMsg('');
    }
  }, [isOpen]);

  if (!isOpen) return null;

  const handleStartCreate = () => {
    const firstType = types[0]?.type || 'httpBearerAuth';
    setEditingCred({
      id: `cred_${Date.now()}`,
      name: 'My New Credential',
      type: firstType,
      data: {},
    });
  };

  const handleStartEdit = async (item: CredentialSummary) => {
    setLoading(true);
    try {
      if ((window as any).go?.main?.App?.GetCredential) {
        const full = await (window as any).go.main.App.GetCredential(item.id);
        setEditingCred(full);
      } else {
        setEditingCred({
          id: item.id,
          name: item.name,
          type: item.type,
          data: {},
        });
      }
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (!confirm('Bạn có chắc chắn muốn xóa bộ xác thực này không?')) return;
    try {
      if ((window as any).go?.main?.App?.DeleteCredential) {
        await (window as any).go.main.App.DeleteCredential(id);
      }
      setCredentials((prev) => prev.filter((c) => c.id !== id));
      if (editingCred?.id === id) setEditingCred(null);
      onCredentialsChange?.();
    } catch (err) {
      console.error(err);
    }
  };

  const handleSave = async () => {
    if (!editingCred || !editingCred.name.trim()) return;

    try {
      if ((window as any).go?.main?.App?.SaveCredential) {
        await (window as any).go.main.App.SaveCredential(editingCred);
      }
      setStatusMsg('Đã lưu thành công!');
      setTimeout(() => setStatusMsg(''), 2000);
      loadData();
      setEditingCred(null);
      onCredentialsChange?.();
    } catch (err) {
      console.error(err);
      setStatusMsg('Lỗi khi lưu credential');
    }
  };

  const activeTypeDesc = types.find((t) => t.type === editingCred?.type);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4 animate-in fade-in duration-200">
      <div className="bg-slate-900 border border-slate-800 rounded-xl shadow-2xl w-full max-w-2xl overflow-hidden flex flex-col max-h-[85vh]">
        {/* Header */}
        <div className="flex items-center justify-between p-4 border-b border-slate-800 bg-slate-950/60">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-lg bg-sky-500/10 text-sky-400 border border-sky-500/20">
              <ShieldCheck className="w-5 h-5" />
            </div>
            <div>
              <h2 className="text-sm font-semibold text-slate-100">Quản Lý Credentials (Mã Hóa AES Cục Bộ)</h2>
              <p className="text-xs text-slate-400">Lưu trữ an toàn API Keys & Tokens, tái sử dụng cho các node</p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-1.5 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-y-auto p-5 flex flex-col gap-5 text-xs">
          {statusMsg && (
            <div className="p-2.5 rounded-lg bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 flex items-center gap-2">
              <Check className="w-4 h-4" />
              <span>{statusMsg}</span>
            </div>
          )}

          {editingCred ? (
            /* Edit / Create Form */
            <div className="flex flex-col gap-4 bg-slate-950/40 p-4 rounded-lg border border-slate-800">
              <div className="flex items-center justify-between">
                <span className="font-semibold text-sky-400 text-sm">
                  {credentials.some((c) => c.id === editingCred.id) ? 'Chỉnh Sửa Credential' : 'Tạo Credential Mới'}
                </span>
                <button
                  onClick={() => setEditingCred(null)}
                  className="text-slate-400 hover:text-white text-xs underline"
                >
                  Quay lại danh sách
                </button>
              </div>

              {/* Name */}
              <div className="flex flex-col gap-1.5">
                <label className="text-slate-300 font-medium">Tên Gợi Nhớ (Name)</label>
                <input
                  type="text"
                  value={editingCred.name}
                  onChange={(e) => setEditingCred({ ...editingCred, name: e.target.value })}
                  placeholder="Ví dụ: GitHub Personal Token, Telegram Bot Token..."
                  className="w-full bg-slate-900 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500"
                />
              </div>

              {/* Type */}
              <div className="flex flex-col gap-1.5">
                <label className="text-slate-300 font-medium">Loại Xác Thực (Type)</label>
                <select
                  value={editingCred.type}
                  onChange={(e) =>
                    setEditingCred({
                      ...editingCred,
                      type: e.target.value,
                      data: {},
                    })
                  }
                  className="w-full bg-slate-900 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500"
                >
                  {types.map((t) => (
                    <option key={t.type} value={t.type}>
                      {t.displayName}
                    </option>
                  ))}
                </select>
                {activeTypeDesc && (
                  <p className="text-[11px] text-slate-400 italic">{activeTypeDesc.description}</p>
                )}
              </div>

              {/* Dynamic properties of chosen credential type */}
              {activeTypeDesc?.properties.map((p) => {
                const val = editingCred.data?.[p.name] || '';
                return (
                  <div key={p.name} className="flex flex-col gap-1.5">
                    <label className="text-slate-300 font-medium flex items-center gap-1">
                      <span>{p.displayName || p.name}</span>
                      {p.required && <span className="text-rose-400">*</span>}
                    </label>
                    <input
                      type={p.name.toLowerCase().includes('pass') || p.name.toLowerCase().includes('token') ? 'password' : 'text'}
                      value={val}
                      placeholder={p.placeholder}
                      onChange={(e) =>
                        setEditingCred({
                          ...editingCred,
                          data: {
                            ...editingCred.data,
                            [p.name]: e.target.value,
                          },
                        })
                      }
                      className="w-full bg-slate-900 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 text-xs focus:outline-none focus:border-sky-500 font-mono"
                    />
                  </div>
                );
              })}

              <div className="flex justify-end gap-2 mt-2">
                <button
                  onClick={() => setEditingCred(null)}
                  className="px-3.5 py-1.5 rounded-lg border border-slate-700 text-slate-300 hover:bg-slate-800 transition-colors"
                >
                  Hủy
                </button>
                <button
                  onClick={handleSave}
                  className="px-4 py-1.5 rounded-lg bg-sky-600 hover:bg-sky-500 text-white font-medium shadow-sm transition-colors"
                >
                  Lưu Bảo Mật
                </button>
              </div>
            </div>
          ) : (
            /* Credentials List */
            <div className="flex flex-col gap-3">
              <div className="flex items-center justify-between">
                <span className="text-slate-400 font-medium">Danh sách ({credentials.length})</span>
                <button
                  onClick={handleStartCreate}
                  className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-sky-600/90 hover:bg-sky-500 text-white font-medium transition-colors"
                >
                  <Plus className="w-3.5 h-3.5" />
                  <span>Tạo Mới</span>
                </button>
              </div>

              {credentials.length === 0 ? (
                <div className="py-8 text-center text-slate-500 italic border border-dashed border-slate-800 rounded-lg">
                  Chưa có credential nào. Bấm "Tạo Mới" để thêm API Token bảo mật.
                </div>
              ) : (
                <div className="flex flex-col gap-2">
                  {credentials.map((cred) => (
                    <div
                      key={cred.id}
                      className="flex items-center justify-between p-3 rounded-lg bg-slate-950/60 border border-slate-800/80 hover:border-slate-700 transition-all"
                    >
                      <div className="flex items-center gap-3">
                        <div className="p-2 rounded-md bg-slate-800/80 text-amber-400">
                          <Key className="w-4 h-4" />
                        </div>
                        <div>
                          <div className="font-semibold text-slate-200">{cred.name}</div>
                          <div className="text-[11px] text-slate-400 font-mono">{cred.type}</div>
                        </div>
                      </div>

                      <div className="flex items-center gap-1">
                        <button
                          onClick={() => handleStartEdit(cred)}
                          className="p-1.5 rounded text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
                          title="Chỉnh sửa"
                        >
                          <Edit2 className="w-3.5 h-3.5" />
                        </button>
                        <button
                          onClick={() => handleDelete(cred.id)}
                          className="p-1.5 rounded text-rose-400 hover:text-rose-300 hover:bg-rose-500/10 transition-colors"
                          title="Xóa"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
