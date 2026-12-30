import type { CaptureResult } from 'posthog-js';
import { matchPath } from 'react-router';

const screens = [
  { path: '/', app: 'app_shelf', page: 'home' },
  { path: '/students', app: 'student_insights', page: 'profiles' },
  { path: '/posts', app: 'parents_gateway', page: 'posts' },
  { path: '/groups', app: 'parents_gateway', page: 'groups' },
] as const;

const unknownScreen = { app: 'unknown', page: 'unknown' } as const;

export function getAnalyticsScreen(pathname: string) {
  const { app, page } = screens.find(({ path }) => matchPath(path, pathname)) ?? unknownScreen;
  return { app, page };
}

const eventCatalog = {
  page_viewed: {},
  help_menu_opened: {
    placement: ['sidebar'],
  },
  help_link_clicked: {
    placement: ['sidebar'],
    link: ['send_feedback', 'help_centre'],
  },
} as const satisfies Record<string, Record<string, readonly string[]>>;

type AnalyticsEventName = keyof typeof eventCatalog;

type AnalyticsEventProperties<Name extends AnalyticsEventName> = {
  [
    Property in keyof (typeof eventCatalog)[Name]
  ]: (typeof eventCatalog)[Name][Property] extends readonly (infer Value)[] ? Value : never;
};

export type AnalyticsEvent = {
  [Name in AnalyticsEventName]: keyof (typeof eventCatalog)[Name] extends never
    ? [name: Name]
    : [name: Name, properties: AnalyticsEventProperties<Name>];
}[AnalyticsEventName];

function isAnalyticsEventName(name: string): name is AnalyticsEventName {
  return Object.hasOwn(eventCatalog, name);
}

export function sanitizeEventProperties(
  name: string,
  properties: Record<string, unknown> | undefined,
): Record<string, string> | null {
  if (!isAnalyticsEventName(name) || !properties) return null;

  const screen = [...screens, unknownScreen].find(
    ({ app, page }) => app === properties.app && page === properties.page,
  );
  if (!screen) return null;

  const approved: Record<string, string> = { app: screen.app, page: screen.page };
  for (const [key, allowedValues] of Object.entries<readonly string[]>(eventCatalog[name])) {
    const value = properties[key];
    if (typeof value !== 'string' || !allowedValues.includes(value)) return null;
    approved[key] = value;
  }
  return approved;
}

export function toSendableEvent(event: CaptureResult | null, token: string) {
  if (!event) return null;
  const approved = sanitizeEventProperties(event.event, event.properties);
  if (!approved) return null;

  return {
    ...event,
    properties: {
      ...approved,
      source: 'teacher_workspace_host',
      token,
      distinct_id: event.properties?.distinct_id,
      $process_person_profile: false,
    },
  };
}
