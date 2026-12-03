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
