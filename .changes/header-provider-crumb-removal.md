---
type: change
---

The top bar no longer repeats the provider icon and name on the
provider detail page. The breadcrumb segment (Providers link, chevron,
provider icon, provider name) is gone, so the strip is identical on
every page: menu toggle on the left, search / notifications / account
on the right. The detail card carries the provider name, and Back to
Providers lives on the page itself. The now-unread TopBar props
(activeTab, selectedProvider, onBackToProviders) stay in the props
type because App.svelte passes them, following the pageTitle
precedent.

While in the file: the donate modal's Telegram group link pointed at
the old project's Pages redirect (luqman-v1.github.io/9router-go/tg);
it now points at this project's own redirect page
(Shannzx10.github.io/9router-next/tg), which is what site/tg.html in
this repo is published as.
