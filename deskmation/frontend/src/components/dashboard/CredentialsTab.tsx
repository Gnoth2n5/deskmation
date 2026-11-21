import { localizeCredential, t } from "../../i18n";
import { Button } from '../ui/Button';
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
        setTypes((tList || []).map(localizeCredential));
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
    if (!confirm(t("credentialsTab.areYouSureYouWantToDeleteCredential", { p0: name }))) return;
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
    <div role="region" aria-label={t("credentialsTab.credentialList")} tabIndex={0} className="flex-1 flex flex-col h-full min-h-0 overflow-y-auto custom-scrollbar px-8 py-6">
      {/* Header */}
      <div className="flex items-center justify-between pb-6 border-b border-slate-800/80">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-white flex items-center gap-2.5">
            <Key className="w-6 h-6 text-amber-400" />
            <span>{t("credentialsTab.credentials")}</span>
          </h1>
          <p className="text-xs text-slate-400 mt-1">{t("credentialsTab.storeAndManageApiKeysBearerTokensAndPasswords")}</p>
        </div>

        <Button variant="primary" size="sm" onClick={() => setIsModalOpen(true)}>
          <Plus className="w-4 h-4" />
          <span>{t("credentialsTab.newCredential")}</span>
        </Button>
      </div>

      {/* Security Banner */}
      <div className="my-6 p-4 rounded-xl bg-amber-500/5 border border-amber-500/20 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="w-9 h-9 rounded-lg bg-amber-500/10 flex items-center justify-center text-amber-400 flex-shrink-0">
            <ShieldCheck className="w-5 h-5" />
          </div>
          <div>
            <h4 className="text-xs font-semibold text-amber-200">{t("credentialsTab.zeroLeakageLocalVault")}</h4>
            <p className="text-[11px] text-slate-400 mt-0.5">{t("credentialsTab.secretFieldsAreEncryptedUsingHardwareAes256Gcm")}</p>
          </div>
        </div>
        <span className="text-[11px] font-mono text-amber-400/80 bg-amber-500/10 px-2.5 py-1 rounded border border-amber-500/20">{t("credentialsTab.aes256Gcm")}</span>
      </div>

      {/* Search Bar */}
      <div className="relative max-w-md mb-4">
        <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
        <input
          type="text"
          placeholder={t("credentialsTab.searchCredentials")}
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
          <h3 className="text-base font-semibold text-white">{t("credentialsTab.noCredentialsCreated")}</h3>
          <p className="text-xs text-slate-400 max-w-sm mt-1 mb-6">{t("credentialsTab.addCredentialsToAuthenticateYourHttpRequestsDatabaseNodes")}</p>
          <Button variant="primary" size="sm" onClick={() => setIsModalOpen(true)}>
            <Plus className="w-4 h-4" />
            <span>{t("credentialsTab.createNewCredential")}</span>
          </Button>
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
                <p className="text-[11px] text-slate-500 font-mono mt-0.5 truncate">{t("credentialsTab.id")}{cred.id}</p>
              </div>

              <div className="flex items-center justify-between pt-4 mt-4 border-t border-slate-800/80">
                <span className="text-[10px] text-slate-500 flex items-center gap-1">
                  <Lock className="w-3 h-3 text-emerald-400" />{t("credentialsTab.encrypted")}</span>

                <div className="flex items-center gap-1">
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={t("credentialsTab.editCredential", { p0: cred.name })}
                    onClick={() => setIsModalOpen(true)}
                    title={t("credentialsTab.editCredential2")}
                  >
                    <Edit2 className="w-3.5 h-3.5" />
                  </Button>

                  <Button
                    variant="danger"
                    size="icon"
                    aria-label={t("credentialsTab.deleteCredential", { p0: cred.name })}
                    onClick={() => handleDelete(cred.id, cred.name)}
                    title={t("credentialsTab.deleteCredential2")}
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </Button>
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

