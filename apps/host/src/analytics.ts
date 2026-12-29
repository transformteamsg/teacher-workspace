import type { PostHog } from 'posthog-js';

import {
  type AnalyticsEvent,
  getAnalyticsScreen,
  sanitizeEventProperties,
} from './analytics-events';
import type { PostHogConfig } from './stores/preloaded-state';

// Resolves to undefined when the SDK fails to load, so a blocked request never breaks the app.
let client: Promise<PostHog | undefined> | undefined;

export function initAnalytics(config: PostHogConfig | undefined) {
  if (!config) return;
  const { projectToken, host } = config;

  client = import('posthog-js').then(
    ({ default: posthog }) => {
      initPostHog(posthog, projectToken, host);
      return posthog;
    },
    () => undefined,
  );
}

function initPostHog(posthog: PostHog, token: string, host: string) {
  posthog.init(token, {
    api_host: host,
    autocapture: false,
    capture_pageview: false,
    capture_pageleave: false,
    capture_exceptions: false,
    disable_session_recording: true,
    disable_external_dependency_loading: true,
    advanced_disable_flags: true,
    person_profiles: 'never',
    persistence: 'memory',
    before_send(event) {
      if (!event) return null;
      const approved = sanitizeEventProperties(event.event, event.properties);
      if (!approved) return null;

      // The SDK adds URLs and referrers even to manually captured events.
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
    },
  });
}

export function track(...[name, properties]: AnalyticsEvent) {
  if (!client) return;

  const eventProperties = { ...properties, ...getAnalyticsScreen(window.location.pathname) };
  void client.then((posthog) => posthog?.capture(name, eventProperties));
}
