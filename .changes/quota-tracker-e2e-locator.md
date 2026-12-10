### Quota Tracker — restore the Antigravity card e2e locator

- The quota tracker redesign (`bdf2f4c7`) replaced the account card's
  `rounded-[14px]` panel with the `rounded-[10px]` register used by every other
  redesigned page, and two Antigravity e2e suites still located the card by that
  class. Both then waited 30 s for an element that no longer existed, timed out,
  and — because a timed-out test leaves the browser for the rest of the file —
  reported every later assertion in the file as "browser has been closed".
- The card now carries a semantic `data-quota-card` hook, and
  `antigravityQuotaCard` / `antigravityPlanBadge` target that instead of a
  styling class. Both files pass again:
  `bun test e2e/antigravityQuotaCard.test.ts e2e/antigravityPlanBadge.test.ts`
  → 8 pass / 0 fail.
- The assertions themselves are unchanged: the account card, the plan badge and
  the ambiguous-tier explanation are the same contract they always were. Only
  the selector that reaches the card changed.
