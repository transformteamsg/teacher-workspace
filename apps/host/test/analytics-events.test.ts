import assert from 'node:assert/strict';
import { describe, it } from 'node:test';

import {
  getAnalyticsScreen,
  sanitizeEventProperties,
  toSendableEvent,
} from '../src/analytics-events.ts';

describe('getAnalyticsScreen', () => {
  it('maps known host pages to fixed app and page labels', () => {
    assert.deepEqual(getAnalyticsScreen('/'), { app: 'app_shelf', page: 'home' });
    assert.deepEqual(getAnalyticsScreen('/students'), {
      app: 'student_insights',
      page: 'profiles',
    });
    assert.deepEqual(getAnalyticsScreen('/posts'), { app: 'parents_gateway', page: 'posts' });
    assert.deepEqual(getAnalyticsScreen('/groups/'), { app: 'parents_gateway', page: 'groups' });
  });

  it('does not guess the screen from a nested remote URL', () => {
    assert.deepEqual(getAnalyticsScreen('/posts/record-123'), { app: 'unknown', page: 'unknown' });
  });
});

describe('sanitizeEventProperties', () => {
  it('keeps only approved properties on a registered event', () => {
    const result = sanitizeEventProperties('page_viewed', {
      app: 'app_shelf',
      page: 'home',
      $current_url: 'https://example.invalid/path',
      email: 'teacher@example.invalid',
    });

    assert.deepEqual(result, { app: 'app_shelf', page: 'home' });
  });

  it('drops unregistered events', () => {
    assert.equal(sanitizeEventProperties('$pageview', { app: 'app_shelf' }), null);
    assert.equal(sanitizeEventProperties('constructor', {}), null);
  });

  it('keeps the chosen Help link and its placement without sending its destination', () => {
    const result = sanitizeEventProperties('help_link_clicked', {
      app: 'parents_gateway',
      page: 'posts',
      placement: 'sidebar',
      link: 'send_feedback',
      href: 'https://example.invalid/feedback',
    });

    assert.deepEqual(result, {
      app: 'parents_gateway',
      page: 'posts',
      placement: 'sidebar',
      link: 'send_feedback',
    });
  });

  it('keeps the placement when the Help menu is opened', () => {
    const result = sanitizeEventProperties('help_menu_opened', {
      app: 'app_shelf',
      page: 'home',
      placement: 'sidebar',
    });

    assert.deepEqual(result, { app: 'app_shelf', page: 'home', placement: 'sidebar' });
  });

  it('drops events with missing or unapproved property values', () => {
    assert.equal(sanitizeEventProperties('page_viewed', { app: 'app_shelf' }), null);
    assert.equal(sanitizeEventProperties('page_viewed', { app: 'app_shelf', page: 'posts' }), null);
    assert.equal(
      sanitizeEventProperties('help_link_clicked', { app: 'app_shelf', page: 'home' }),
      null,
    );
    for (const link of [undefined, 'https://example.invalid/feedback']) {
      assert.equal(
        sanitizeEventProperties('help_link_clicked', {
          app: 'app_shelf',
          page: 'home',
          placement: 'sidebar',
          link,
        }),
        null,
      );
    }
  });
});

describe('toSendableEvent', () => {
  it('sends a page view with only approved properties', () => {
    const sent = toSendableEvent(
      {
        uuid: 'event-1',
        event: 'page_viewed',
        properties: {
          app: 'app_shelf',
          page: 'home',
          distinct_id: 'visitor-1',
          $current_url: 'https://example.invalid/path',
        },
      },
      'phc_test',
    );

    assert.deepEqual(sent?.properties, {
      app: 'app_shelf',
      page: 'home',
      source: 'teacher_workspace_host',
      token: 'phc_test',
      distinct_id: 'visitor-1',
      $process_person_profile: false,
    });
  });

  it('sends a Help link click with the chosen link and without its destination', () => {
    const sent = toSendableEvent(
      {
        uuid: 'event-2',
        event: 'help_link_clicked',
        properties: {
          app: 'parents_gateway',
          page: 'posts',
          placement: 'sidebar',
          link: 'send_feedback',
          distinct_id: 'visitor-1',
          href: 'https://example.invalid/feedback',
        },
      },
      'phc_test',
    );

    assert.deepEqual(sent?.properties, {
      app: 'parents_gateway',
      page: 'posts',
      placement: 'sidebar',
      link: 'send_feedback',
      source: 'teacher_workspace_host',
      token: 'phc_test',
      distinct_id: 'visitor-1',
      $process_person_profile: false,
    });
  });

  it('drops an event that is not registered', () => {
    const sent = toSendableEvent(
      { uuid: 'event-3', event: '$pageview', properties: { app: 'app_shelf', page: 'home' } },
      'phc_test',
    );

    assert.equal(sent, null);
  });
});
