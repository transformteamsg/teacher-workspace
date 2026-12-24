import assert from 'node:assert/strict';
import { describe, it } from 'node:test';

import { getAnalyticsScreen, sanitizeEventProperties } from '../src/analytics-events.ts';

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

  it('keeps the Help link placement without sending its destination', () => {
    const result = sanitizeEventProperties('help_link_clicked', {
      app: 'parents_gateway',
      page: 'posts',
      placement: 'sidebar',
      href: 'https://example.invalid/feedback',
    });

    assert.deepEqual(result, { app: 'parents_gateway', page: 'posts', placement: 'sidebar' });
  });

  it('drops events with missing or unapproved property values', () => {
    assert.equal(sanitizeEventProperties('page_viewed', { app: 'app_shelf' }), null);
    assert.equal(sanitizeEventProperties('page_viewed', { app: 'app_shelf', page: 'posts' }), null);
    assert.equal(
      sanitizeEventProperties('help_link_clicked', { app: 'app_shelf', page: 'home' }),
      null,
    );
  });
});
