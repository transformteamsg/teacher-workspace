# Teacher Workspace analytics

Use this guide when adding or changing a product analytics event. The goal is to compare behavior across Teacher Workspace without collecting data we don't need.

## Name the action

- Use `snake_case` and describe what happened: `page_viewed`, `help_link_clicked`, or `sign_in_succeeded`.
- Reuse an event name across apps when it measures the same action. Use properties for breakdowns instead of putting the app, page, or sender in the event name.
- Name the outcome you can observe. A click on Help doesn't mean the feedback form loaded or was submitted. A page view doesn't mean the user just signed in.
- Track an outcome where it happens. The host owns its page views and UI interactions; the Go backend should own successful sign-ins if we add that metric. Don't count the same outcome in both places.

## Use consistent properties

Use `snake_case` for property names and fixed values. Add a property only when it answers a reporting question.

| Property | Meaning | When to use it |
| --- | --- | --- |
| `source` | The component that sent the event, such as `teacher_workspace_host` or `teacher_workspace_api`. | Required on host UI events. The sender sets it centrally. |
| `app` | The product area the user was viewing: `app_shelf`, `student_insights`, or `parents_gateway`. | Required on host UI events. The sender derives it from the current screen. |
| `page` | The screen within `app`, such as `home`, `posts`, or `groups`. | Required on host UI events. The sender uses a fixed label, never a URL, route parameter, or page title. |
| `placement` | Where a control appeared, such as `sidebar` or `header`. | Use it when you need to distinguish entry points. It isn't a substitute for `app` or `page`. |
| `link` | Which link was chosen, such as `send_feedback` or `help_centre`. | Required on `help_link_clicked`. Use a fixed label, never the URL. |

### Shared UI

The sidebar belongs to the host and appears on multiple pages. Opening the Help menu on Posts sends `app: 'parents_gateway'`, `page: 'posts'`, and `placement: 'sidebar'`. For an unmapped screen, including a nested remote route the host doesn't recognize, set both `app` and `page` to `unknown`. Exclude `unknown` from page-level ratios.

## Events in use

| Event | Properties sent | What it measures |
| --- | --- | --- |
| `page_viewed` | `source`, `app: 'app_shelf'`, `page: 'home'` | The App Shelf was shown. A reload or a return to the page can count as another view. |
| `help_menu_opened` | `source`, current `app` and `page`, `placement: 'sidebar'` | The user opened the sidebar Help menu, not that they followed one of its links. |
| `help_link_clicked` | `source`, current `app` and `page`, `placement: 'sidebar'`, `link: 'send_feedback'` or `'help_centre'` | The user chose a link in the Help menu, by click or keyboard. A middle click isn't counted. It doesn't mean the page loaded or the form was submitted. |

Only the App Shelf emits `page_viewed`. To report Help menu opens per App Shelf view, filter both events to `app: 'app_shelf'` and `page: 'home'` over the same period. Don't calculate that ratio for other pages until they emit page views too.

To see what users chose, break `help_link_clicked` down by `link`. To see how often they chose nothing, use a funnel from `help_menu_opened` to `help_link_clicked`.

## Add and verify an event

1. Write down what the event measures, when it fires, and which properties a report needs.
2. For a host event, register its name and approved values in the [event catalog](../apps/host/src/analytics-events.ts). Call `track()` from the page or component that owns the action. The [host sender](../apps/host/src/analytics.ts) rejects unregistered events or invalid values and strips unapproved properties before sending.
3. Don't send raw URLs, teacher or student identifiers, user-entered text, or auth data. Keep autocapture and session replay off unless separately reviewed and approved.
4. Verify on staging with an approved PostHog test project. In Live Events, confirm the action sends exactly one event with the expected name and approved properties, and that unrelated actions don't trigger it.

PostHog is configured at server runtime, not during the frontend build. Follow [Configuring PostHog](../CONTRIBUTING.md#configuring-posthog) for deployment setup. Use a public project token, never a personal API key.
