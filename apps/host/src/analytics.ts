import posthog from 'posthog-js';

import {
  type AnalyticsEvent,
  getAnalyticsScreen,
  sanitizeEventProperties,
} from './analytics-events';

const token = import.meta.env.PUBLIC_POSTHOG_PROJECT_TOKEN?.trim();
const host = import.meta.env.PUBLIC_POSTHOG_HOST?.trim();

export function initAnalytics() {
  if (!token && !host) return;
  if (!token || !host) {
    console.warn('PostHog requires both PUBLIC_POSTHOG_PROJECT_TOKEN and PUBLIC_POSTHOG_HOST.');
    return;
  }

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
  if (!token || !host) return;
  posthog.capture(name, { ...properties, ...getAnalyticsScreen(window.location.pathname) });
}
