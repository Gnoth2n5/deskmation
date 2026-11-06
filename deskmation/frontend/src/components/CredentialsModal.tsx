import { Button } from './ui/Button';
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
  const [saving, setSaving] = useState(false);
  const [statusMsg, setStatusMsg] = useState('');

  // Tải danh sách credentials và các loại types từ backend Go
  const loadData = async () => {
    try {
      if ((window as any).go?.main?.App?.GetCredentialTypes) {
        const tList = await (window as any).go.main.App.GetCredentialTypes();
        setTypes(tList || []);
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
    if (!editingCred || !editingCred.name.trim() || saving) return;

    setSaving(true);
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
    } finally {
      setSaving(false);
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
          <Button
            variant="ghost"
            size="icon"
            aria-label="Close credentials"
            disabled={saving}
            onClick={onClose}
          >
            <X className="w-4 h-4" />
          </Button>
        </div>

        {/* Content */}
        <div role="region" aria-label="Credential details" tabIndex={0} className="flex-1 min-h-0 overflow-y-auto custom-scrollbar p-5 flex flex-col gap-5 text-xs">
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
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={saving}
                  onClick={() => setEditingCred(null)}
                >
                  Quay lại danh sách
                </Button>
              </div>

              {/* Name */}
              <div className="flex flex-col gap-1.5">
                <label className="text-slate-300 font-medium">Tên Gợi Nhớ (Name)</label>
                <input
                  type="text"
                  disabled={saving}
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
                  disabled={saving}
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
                      disabled={saving}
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
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={saving}
                  onClick={() => setEditingCred(null)}
                >
                  Hủy
                </Button>
                <Button
                  variant="primary"
                  size="sm"
                  loading={saving}
                  disabled={saving}
                  onClick={handleSave}
                >
                  Lưu Bảo Mật
                </Button>
              </div>
            </div>
          ) : (
            /* Credentials List */
            <div className="flex flex-col gap-3">
              <div className="flex items-center justify-between">
                <span className="text-slate-400 font-medium">Danh sách ({credentials.length})</span>
                <Button variant="primary" size="sm" disabled={saving} onClick={handleStartCreate}>
                  <Plus className="w-3.5 h-3.5" />
                  <span>Tạo Mới</span>
                </Button>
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
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label={`Edit credential ${cred.name}`}
                          loading={loading}
                          disabled={saving}
                          onClick={() => handleStartEdit(cred)}
                          title="Chỉnh sửa"
                        >
                          <Edit2 className="w-3.5 h-3.5" />
                        </Button>
                        <Button
                          variant="danger"
                          size="icon"
                          aria-label={`Delete credential ${cred.name}`}
                          disabled={saving}
                          onClick={() => handleDelete(cred.id)}
                          title="Xóa"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </Button>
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
