import React, { useState, useEffect } from 'react';
import { Key, Plus, Trash2, Edit2, ShieldCheck, Lock, Search } from 'lucide-react';
import { CredentialSummary, Credential, CredentialTypeDescriptor } from '../../types/workflow';
import { CredentialsModal } from '../CredentialsModal';

export const CredentialsTab: React.FC = () => {
  const [credentials, setCredentials] = useState<CredentialSummary[]>([]);
  const [types, setTypes] = useState<CredentialTypeDescriptor[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [loading, setLoading] = useState(false);

  const loadData = async () => {
    setLoading(true);
    try {
      // @ts-ignore
      if (window.go?.main?.App?.GetCredentialTypes) {
        // @ts-ignore
        const tList = await window.go.main.App.GetCredentialTypes();
        setTypes(tList || []);
      }
      // @ts-ignore
      if (window.go?.main?.App?.ListCredentials) {
        // @ts-ignore
        const cList = await window.go.main.App.ListCredentials();
        setCredentials(cList || []);
      }
    } catch (err) {
      console.error('Failed to load credentials:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const handleDelete = async (id: string, name: string) => {
    if (!confirm(`Are you sure you want to delete credential "${name}"?`)) return;
    try {
      // @ts-ignore
      if (window.go?.main?.App?.DeleteCredential) {
        // @ts-ignore
        await window.go.main.App.DeleteCredential(id);
        loadData();
      }
    } catch (err) {
      console.error('Failed to delete credential:', err);
    }
  };

  const filtered = credentials.filter((c) =>
    (c.name || '').toLowerCase().includes(searchQuery.toLowerCase()) ||
    (c.type || '').toLowerCase().includes(searchQuery.toLowerCase())
  );

  const getTypeDisplayName = (typeKey: string) => {
    const found = types.find((t) => t.type === typeKey);
    return found ? found.displayName : typeKey;
  };

  return (
    <div className="flex-1 flex flex-col h-full overflow-y-auto px-8 py-6">
      {/* Header */}
      <div className="flex items-center justify-between pb-6 border-b border-slate-800/80">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-white flex items-center gap-2.5">
            <Key className="w-6 h-6 text-amber-400" />
            <span>Credentials</span>
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Store and manage API keys, bearer tokens, and passwords encrypted with AES-256-GCM Vault
          </p>
        </div>

        <button
          onClick={() => setIsModalOpen(true)}
          className="flex items-center gap-2 px-4 py-2 rounded-lg text-xs font-semibold text-slate-900 bg-amber-400 hover:bg-amber-300 shadow-sm shadow-amber-400/20 transition-all cursor-pointer"
        >
          <Plus className="w-4 h-4" />
          <span>New Credential</span>
        </button>
      </div>

      {/* Security Banner */}
      <div className="my-6 p-4 rounded-xl bg-amber-500/5 border border-amber-500/20 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="w-9 h-9 rounded-lg bg-amber-500/10 flex items-center justify-center text-amber-400 flex-shrink-0">
            <ShieldCheck className="w-5 h-5" />
          </div>
          <div>
            <h4 className="text-xs font-semibold text-amber-200">Zero-Leakage Local Vault</h4>
            <p className="text-[11px] text-slate-400 mt-0.5">
              Secret fields are encrypted using hardware AES-256-GCM keys on your local machine. They are never sent to external cloud servers.
            </p>
          </div>
        </div>
        <span className="text-[11px] font-mono text-amber-400/80 bg-amber-500/10 px-2.5 py-1 rounded border border-amber-500/20">
          AES-256-GCM
        </span>
      </div>

      {/* Search Bar */}
      <div className="relative max-w-md mb-4">
        <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
        <input
          type="text"
          placeholder="Search credentials..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full bg-slate-900/80 border border-slate-800 rounded-lg pl-9 pr-4 py-2 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-amber-400 transition-all"
        />
      </div>

      {/* Credentials List */}
      {filtered.length === 0 ? (
        <div className="flex-1 flex flex-col items-center justify-center py-16 border border-dashed border-slate-800 rounded-2xl bg-slate-900/20 text-center">
          <div className="w-14 h-14 rounded-2xl bg-slate-900 border border-slate-800 flex items-center justify-center text-slate-500 mb-4">
            <Key className="w-7 h-7" />
          </div>
          <h3 className="text-base font-semibold text-white">No credentials created</h3>
          <p className="text-xs text-slate-400 max-w-sm mt-1 mb-6">
            Add credentials to authenticate your HTTP requests, database nodes, and third-party APIs.
          </p>
          <button
            onClick={() => setIsModalOpen(true)}
            className="flex items-center gap-2 px-4 py-2 rounded-lg text-xs font-semibold text-slate-900 bg-amber-400 hover:bg-amber-300 transition-all cursor-pointer"
          >
            <Plus className="w-4 h-4" />
            <span>Create new credential</span>
          </button>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {filtered.map((cred) => (
            <div
              key={cred.id}
              className="bg-slate-900/50 border border-slate-800/80 hover:border-slate-700 rounded-xl p-4 flex flex-col justify-between transition-all"
            >
              <div>
                <div className="flex items-center justify-between">
                  <div className="w-8 h-8 rounded-lg bg-amber-500/10 border border-amber-500/20 flex items-center justify-center text-amber-400">
                    <Key className="w-4 h-4" />
                  </div>
                  <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700/50">
                    {getTypeDisplayName(cred.type)}
                  </span>
                </div>

                <h4 className="font-semibold text-sm text-slate-100 mt-3 truncate">{cred.name}</h4>
                <p className="text-[11px] text-slate-500 font-mono mt-0.5 truncate">ID: {cred.id}</p>
              </div>

              <div className="flex items-center justify-between pt-4 mt-4 border-t border-slate-800/80">
                <span className="text-[10px] text-slate-500 flex items-center gap-1">
                  <Lock className="w-3 h-3 text-emerald-400" />
                  Encrypted
                </span>

                <div className="flex items-center gap-1">
                  <button
                    onClick={() => setIsModalOpen(true)}
                    title="Edit credential"
                    className="p-1.5 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-all cursor-pointer"
                  >
                    <Edit2 className="w-3.5 h-3.5" />
                  </button>

                  <button
                    onClick={() => handleDelete(cred.id, cred.name)}
                    title="Delete credential"
                    className="p-1.5 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-rose-500/10 transition-all cursor-pointer"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Credentials Modal */}
      <CredentialsModal
        isOpen={isModalOpen}
        onClose={() => {
          setIsModalOpen(false);
          loadData();
        }}
        onCredentialsChange={loadData}
      />
    </div>
  );
};

