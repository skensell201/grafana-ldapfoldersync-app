import React, { useState, ChangeEvent } from 'react';
import { PluginConfigPageProps, AppPluginMeta, PluginMeta } from '@grafana/data';
import { getBackendSrv, locationService } from '@grafana/runtime';
import { Field, Input, Switch, Button, FieldSet, SecretInput } from '@grafana/ui';
import { AppSettings } from '../types';

export type AppConfigProps = PluginConfigPageProps<AppPluginMeta<AppSettings>>;

type FormState = AppSettings & {
  ldapBindPasswordSet: boolean;
  ldapBindPassword: string;
  grafanaServiceTokenSet: boolean;
  grafanaServiceToken: string;
};

export function AppConfig({ plugin }: AppConfigProps) {
  const { jsonData, secureJsonFields } = plugin.meta;

  const [state, setState] = useState<FormState>({
    ldap: jsonData?.ldap ?? {
      ldapHost: '',
      ldapPort: 636,
      ldapUseTLS: true,
      ldapBindDN: '',
      ldapBaseDN: '',
      ldapUserLoginAttr: 'sAMAccountName',
      ldapEmailAttr: 'mail',
      ldapNestedGroups: true,
      ldapUseToml: true,
      ldapTomlPath: '/etc/grafana/ldap.toml',
    },
    grafanaAPI: jsonData?.grafanaAPI ?? { grafanaBaseURL: window.location.origin },
    mappings: jsonData?.mappings ?? [],
    syncIntervalMinutes: jsonData?.syncIntervalMinutes ?? 15,
    ldapBindPasswordSet: Boolean(secureJsonFields?.['ldapBindPassword']),
    ldapBindPassword: '',
    grafanaServiceTokenSet: Boolean(secureJsonFields?.['grafanaServiceToken']),
    grafanaServiceToken: '',
  });

  const onSave = () => {
    updatePluginAndReload(plugin.meta.id, {
      enabled: true,
      pinned: true,
      jsonData: {
        ldap: state.ldap,
        grafanaAPI: state.grafanaAPI,
        mappings: state.mappings,
        syncIntervalMinutes: state.syncIntervalMinutes,
      },
      secureJsonData: {
        ...(state.ldapBindPassword ? { ldapBindPassword: state.ldapBindPassword } : {}),
        ...(state.grafanaServiceToken ? { grafanaServiceToken: state.grafanaServiceToken } : {}),
      },
    });
  };

  return (
    <>
      <FieldSet label="Domain (LDAP) connection">
        <Field
          label="Use Grafana's ldap.toml"
          description="On: read host, port, TLS, bind DN, bind password and base DN from Grafana's own ldap.toml — a single source of truth. Off: configure the connection manually below."
        >
          <Switch
            value={state.ldap.ldapUseToml ?? false}
            onChange={(e) => setState({ ...state, ldap: { ...state.ldap, ldapUseToml: e.currentTarget.checked } })}
          />
        </Field>
        {state.ldap.ldapUseToml && (
          <Field label="Path to ldap.toml" description="Usually /etc/grafana/ldap.toml (the file Grafana's auth.ldap already mounts)">
            <Input
              value={state.ldap.ldapTomlPath ?? '/etc/grafana/ldap.toml'}
              onChange={(e: ChangeEvent<HTMLInputElement>) =>
                setState({ ...state, ldap: { ...state.ldap, ldapTomlPath: e.currentTarget.value } })
              }
            />
          </Field>
        )}
        {!state.ldap.ldapUseToml && (
        <>
        <Field label="Host" description="e.g. dc01.corp.example.com">
          <Input
            value={state.ldap.ldapHost}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, ldap: { ...state.ldap, ldapHost: e.currentTarget.value } })
            }
          />
        </Field>
        <Field label="Port">
          <Input
            type="number"
            value={state.ldap.ldapPort}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, ldap: { ...state.ldap, ldapPort: Number(e.currentTarget.value) } })
            }
          />
        </Field>
        <Field label="Use TLS (LDAPS)">
          <Switch
            value={state.ldap.ldapUseTLS}
            onChange={(e) => setState({ ...state, ldap: { ...state.ldap, ldapUseTLS: e.currentTarget.checked } })}
          />
        </Field>
        <Field label="Bind DN" description="Service account used to search the domain, e.g. CN=svc-grafana,OU=Service Accounts,DC=corp,DC=example,DC=com">
          <Input
            value={state.ldap.ldapBindDN}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, ldap: { ...state.ldap, ldapBindDN: e.currentTarget.value } })
            }
          />
        </Field>
        <Field label="Bind password">
          <SecretInput
            isConfigured={state.ldapBindPasswordSet}
            value={state.ldapBindPassword}
            onReset={() => setState({ ...state, ldapBindPasswordSet: false, ldapBindPassword: '' })}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, ldapBindPassword: e.currentTarget.value })
            }
          />
        </Field>
        <Field label="Base DN" description="e.g. DC=corp,DC=example,DC=com">
          <Input
            value={state.ldap.ldapBaseDN}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, ldap: { ...state.ldap, ldapBaseDN: e.currentTarget.value } })
            }
          />
        </Field>
        <Field label="User login attribute" description="The attribute Grafana stores as the login. Match it to ldap.toml's attributes.username (e.g. cn, sAMAccountName, uid)">
          <Input
            value={state.ldap.ldapUserLoginAttr}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, ldap: { ...state.ldap, ldapUserLoginAttr: e.currentTarget.value } })
            }
          />
        </Field>
        <Field label="User email attribute" description="Attribute holding the user's email (usually mail). Members are matched to Grafana users by login or email.">
          <Input
            value={state.ldap.ldapEmailAttr ?? 'mail'}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, ldap: { ...state.ldap, ldapEmailAttr: e.currentTarget.value } })
            }
          />
        </Field>
        </>
        )}
        <Field
          label="Resolve nested groups"
          description="On: uses the AD LDAP_MATCHING_RULE_IN_CHAIN query (Active Directory only). Off: reads the group's member attribute directly, no nested-group expansion."
        >
          <Switch
            value={state.ldap.ldapNestedGroups}
            onChange={(e) => setState({ ...state, ldap: { ...state.ldap, ldapNestedGroups: e.currentTarget.checked } })}
          />
        </Field>
      </FieldSet>

      <FieldSet label="Grafana API access">
        <Field label="Grafana base URL" description="Usually the same instance the plugin runs in">
          <Input
            value={state.grafanaAPI.grafanaBaseURL}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, grafanaAPI: { ...state.grafanaAPI, grafanaBaseURL: e.currentTarget.value } })
            }
          />
        </Field>
        <Field
          label="Service account token"
          description="Needs Admin role: manage teams, manage folder permissions, read users"
        >
          <SecretInput
            isConfigured={state.grafanaServiceTokenSet}
            value={state.grafanaServiceToken}
            onReset={() => setState({ ...state, grafanaServiceTokenSet: false, grafanaServiceToken: '' })}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, grafanaServiceToken: e.currentTarget.value })
            }
          />
        </Field>
        <Field label="Sync interval (minutes)" description="Also available on-demand via the Sync now button">
          <Input
            type="number"
            value={state.syncIntervalMinutes}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setState({ ...state, syncIntervalMinutes: Number(e.currentTarget.value) })
            }
          />
        </Field>
      </FieldSet>

      <Button onClick={onSave}>Save settings</Button>
    </>
  );
}

async function updatePluginAndReload(pluginId: string, data: Partial<PluginMeta<AppSettings>>) {
  try {
    await getBackendSrv().post(`/api/plugins/${pluginId}/settings`, data);
    locationService.reload();
  } catch (e) {
    console.error('Error while updating the plugin', e);
  }
}
