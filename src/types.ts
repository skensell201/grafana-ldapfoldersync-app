export interface FolderMapping {
  id: string;
  groupDN: string;
  folderUID: string;
  folderTitle: string;
  permission: 'View' | 'Edit' | 'Admin';
  teamID: number;
  teamName: string;
}

export interface LdapSettings {
  ldapHost: string;
  ldapPort: number;
  ldapUseTLS: boolean;
  ldapBindDN: string;
  ldapBaseDN: string;
  ldapUserLoginAttr: string;
  ldapEmailAttr?: string;
  ldapNestedGroups: boolean;
  // When true, the backend reads host/port/TLS/bindDN/bindPassword/baseDN from
  // Grafana's own ldap.toml instead of the fields above.
  ldapUseToml?: boolean;
  ldapTomlPath?: string;
}

export interface GrafanaApiSettings {
  grafanaBaseURL: string;
}

export interface AppSettings {
  ldap: LdapSettings;
  grafanaAPI: GrafanaApiSettings;
  mappings: FolderMapping[];
  syncIntervalMinutes: number;
}

export interface AppSecureSettings {
  ldapBindPassword?: string;
  grafanaServiceToken?: string;
}

export interface SyncResult {
  groupDN: string;
  folder: string;
  added: string[];
  removed: string[];
  errors: string[];
}

export interface GrafanaFolder {
  uid: string;
  title: string;
}
