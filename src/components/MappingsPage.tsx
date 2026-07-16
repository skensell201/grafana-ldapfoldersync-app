import React, { useEffect, useState } from 'react';
import { AppRootProps } from '@grafana/data';
import { getBackendSrv, locationService } from '@grafana/runtime';
import { Button, Input, Select, Alert, InlineFieldRow, InlineField } from '@grafana/ui';
import { AppSettings, FolderMapping, GrafanaFolder, SyncResult } from '../types';

type Props = AppRootProps<AppSettings>;

const PERMISSION_OPTIONS = [
  { label: 'View', value: 'View' },
  { label: 'Edit', value: 'Edit' },
  { label: 'Admin', value: 'Admin' },
];

export function MappingsPage({ meta }: Props) {
  const pluginId = meta.id;
  const [mappings, setMappings] = useState<FolderMapping[]>(meta.jsonData?.mappings ?? []);
  const [folders, setFolders] = useState<GrafanaFolder[]>([]);
  const [results, setResults] = useState<SyncResult[] | null>(null);
  const [syncing, setSyncing] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [newFolder, setNewFolder] = useState<GrafanaFolder | null>(null);
  const [newGroupDN, setNewGroupDN] = useState('');
  const [newPermission, setNewPermission] = useState<'View' | 'Edit' | 'Admin'>('View');

  useEffect(() => {
    getBackendSrv()
      .get(`/api/plugins/${pluginId}/resources/folders`)
      .then(setFolders)
      .catch((e) => setError(String(e)));
  }, [pluginId]);

  const addMapping = () => {
    if (!newFolder || !newGroupDN.trim()) {
      return;
    }
    const cnMatch = newGroupDN.trim().match(/^cn=([^,]+)/i);
    const teamName = `ldapsync-${cnMatch ? cnMatch[1] : newFolder.uid}`;
    setMappings([
      ...mappings,
      {
        id: `${newFolder.uid}-${Date.now()}`,
        groupDN: newGroupDN.trim(),
        folderUID: newFolder.uid,
        folderTitle: newFolder.title,
        permission: newPermission,
        teamID: 0,
        teamName,
      },
    ]);
    setNewGroupDN('');
    setNewFolder(null);
  };

  const removeMapping = (id: string) => {
    setMappings(mappings.filter((m) => m.id !== id));
  };

  const saveMappings = async () => {
    setError(null);
    try {
      await getBackendSrv().post(`/api/plugins/${pluginId}/settings`, {
        enabled: true,
        pinned: true,
        jsonData: {
          ...meta.jsonData,
          mappings,
        },
      });
      locationService.reload();
    } catch (e) {
      setError(String(e));
    }
  };

  const syncNow = async () => {
    setSyncing(true);
    setError(null);
    try {
      const res = await getBackendSrv().post(`/api/plugins/${pluginId}/resources/sync`, {});
      setResults(res);
    } catch (e) {
      setError(String(e));
    } finally {
      setSyncing(false);
    }
  };

  return (
    <div style={{ padding: 16 }}>
      {error && <Alert title="Error" severity="error">{error}</Alert>}

      <h3>Group → folder mappings</h3>
      <p>
        Each row means: members of this domain group are kept in sync with a Grafana team of the same name, and
        that team is granted the given permission on the folder.
      </p>

      <table className="filter-table">
        <thead>
          <tr>
            <th>Folder</th>
            <th>Group DN</th>
            <th>Permission</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {mappings.map((m) => (
            <tr key={m.id}>
              <td>{m.folderTitle}</td>
              <td>{m.groupDN}</td>
              <td>{m.permission}</td>
              <td>
                <Button variant="destructive" size="sm" onClick={() => removeMapping(m.id)}>
                  Remove
                </Button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      <InlineFieldRow>
        <InlineField label="Folder">
          <Select
            width={30}
            options={folders.map((f) => ({ label: f.title, value: f.uid }))}
            value={newFolder?.uid}
            onChange={(opt) => setNewFolder(folders.find((f) => f.uid === opt.value) ?? null)}
          />
        </InlineField>
        <InlineField label="Group DN">
          <Input
            width={50}
            value={newGroupDN}
            placeholder="CN=devops,OU=Groups,DC=corp,DC=example,DC=com"
            onChange={(e) => setNewGroupDN(e.currentTarget.value)}
          />
        </InlineField>
        <InlineField label="Permission">
          <Select
            width={15}
            options={PERMISSION_OPTIONS}
            value={newPermission}
            onChange={(opt) => setNewPermission(opt.value as 'View' | 'Edit' | 'Admin')}
          />
        </InlineField>
        <Button onClick={addMapping}>Add</Button>
      </InlineFieldRow>

      <div style={{ marginTop: 16, display: 'flex', gap: 8 }}>
        <Button onClick={saveMappings}>Save mappings</Button>
        <Button variant="secondary" onClick={syncNow} disabled={syncing}>
          {syncing ? 'Syncing…' : 'Sync now'}
        </Button>
      </div>

      {results && (
        <div style={{ marginTop: 24 }}>
          <h4>Last sync result</h4>
          <table className="filter-table">
            <thead>
              <tr>
                <th>Group</th>
                <th>Folder</th>
                <th>Added</th>
                <th>Removed</th>
                <th>Errors</th>
              </tr>
            </thead>
            <tbody>
              {results.map((r, i) => (
                <tr key={i}>
                  <td>{r.groupDN}</td>
                  <td>{r.folder}</td>
                  <td>{(r.added ?? []).join(', ')}</td>
                  <td>{(r.removed ?? []).join(', ')}</td>
                  <td style={{ color: r.errors?.length ? 'red' : undefined }}>{(r.errors ?? []).join('; ')}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
