---
type: fix
---

Connection rows disagreed with the tabs they were filed under. The
tab classifier (isConnectionError) and the row badge (badgeFor) use
different rules, so an Error-tab row could wear a green "active"
badge (unset testStatus plus a stored lastError classifies as error
but badges as active), and an Active-tab row in quota cooldown
showed the green badge next to its raw lastError text and a wrapped
three-line "Quota Exhausted" pill — reading as a broken key parked
in Active. The 429 keys themselves are correctly in Active: their
persisted test verdict is still active, the quota hit came from live
traffic, and the router skips them only until the cooldown resets.

Display now agrees with classification: the rendered badge is
promoted to error whenever the classifier calls the connection an
error; a row in cooldown drops the green active badge and lets the
cooldown pill speak for it; the cooldown pill is a single nowrap
line; and the raw lastError snippet only renders on rows that are
actually in the error state (the full error block below the row is
unchanged).

Follow-up, same day, on the operator's call: the "correctly in
Active" stance above did not survive contact with the operator —
a key that cannot serve until its quota resets does not read as
active to the person watching the page. The detail page's tab
partition now files quota-exhausted connections under Error (and
the header Errors count follows, since it reads tabCounts), via a
page-local isTabErrorConnection that widens isConnectionError with
the exhausted half of getCooldownInfo. Short rate-limit locks stay
in Active. The shared isConnectionError keeps its test-verdict
meaning for the overview cards.

Second follow-up: within the Error tab the exhausted rows still
looked inconsistent — a row whose last recorded test had failed
wore the red error badge and showed its stored error line, while
an exhausted row whose test verdict was still "active" showed
only the pill, even though the pill itself is derived from that
same stored 429 lastError. The badge promotion now keys off
isTabErrorConnection, so every Error-tab row presents the same:
red error badge, its error line, and the pill naming the reason.
Also on narrow phones the Proxy chip's text label hides (icon
only, with a title) so the nowrap pill no longer tucks under it.
