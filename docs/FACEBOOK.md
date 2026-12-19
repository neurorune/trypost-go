# Connecting Facebook Pages

Facebook Login is owned by Meta, not by TryPost. Every domain that starts a
Facebook login needs its own Meta app: the app ID is public, the app secret is
private to the server, and Meta refuses redirect URIs that belong to another
app.

That is why the hosted TryPost works out of the box: its servers hold TryPost's
own Meta app credentials. The upstream source does not include them —
`.env.example` ships `FACEBOOK_CLIENT_ID=` and `FACEBOOK_CLIENT_SECRET=` blank on
purpose, exactly like this port.

On your own server you need to create one Meta app (about five minutes) and put
its two values in `.env`. You do **not** need App Review or a business
verification when the app is only used by you to manage Pages you already
administer; the app can stay in Development mode.

> The original self-hosted image behaves the same way. It redirects to
> Facebook even when the two values are blank, and Facebook answers
> **"Invalid App ID"**. That redirect is not a connection; it only becomes one
> once a real app ID and secret are present.

## 1. Create the app

1. Open <https://developers.facebook.com/apps/> and sign in with the Facebook
   account that manages your Pages.
2. **Create app**. Pick **Other** as the use case, then **Business** as the app
   type. Name it anything, for example `TryPost self-hosted`.
3. In the app dashboard open **Add product** and add **Facebook Login**
   (choose **Web** if asked).

## 2. Point it at this instance

In **Facebook Login → Settings**:

- **Valid OAuth Redirect URIs:**
  `https://kiwi.mirainikki.xyz/accounts/facebook/callback`
- **Client OAuth Login:** on
- **Web OAuth Login:** on

In **App settings → Basic**:

- **App Domains:** `kiwi.mirainikki.xyz`
- **Privacy Policy URL:** anything on your domain, for example
  `https://kiwi.mirainikki.xyz/privacy`

## 3. Put the credentials on the server

In **App settings → Basic** copy **App ID** and **App Secret**, then edit
`/home/ubuntu/whimsy/.env`:

```dotenv
FACEBOOK_CLIENT_ID=123456789012345
FACEBOOK_CLIENT_SECRET=abcdef0123456789abcdef0123456789
FACEBOOK_CLIENT_REDIRECT=https://kiwi.mirainikki.xyz/accounts/facebook/callback
```

Restart the container:

```bash
cd /home/ubuntu/whimsy && docker compose up -d
```

## 4. Connect

Open **Settings → Channels → Connect → Facebook Page**. Facebook asks for
access to your Pages, then the instance stores a Page token per Page. From then
on, scheduling and publishing text, photos, videos and albums works normally.

## If you already have an app

If you have access to the server that runs the hosted original, you can reuse
its app: copy `FACEBOOK_CLIENT_ID` and `FACEBOOK_CLIENT_SECRET` into this
`.env`, and add this instance's callback URL to that app's **Valid OAuth
Redirect URIs**. Nothing else needs to change.

## The same rule for other networks

X, LinkedIn, Instagram, Threads, TikTok, YouTube, Pinterest, Google Business and
Discord all use the same app-per-domain model. Telegram is different: it only
needs a bot token from [@BotFather](https://t.me/BotFather), no Meta-style app.
This build implements Bluesky, Mastodon, Facebook and both Instagram connection
methods; the remaining connect flows are not ported yet.

## Instagram

Instagram has two connection methods. Both publish through the same Meta
container API and both need `TRYPOST_PUBLIC_URL` to point at a public origin,
because Instagram downloads post media from `TRYPOST_PUBLIC_URL/storage/...`.

- **Instagram** (Instagram API with Instagram Login) uses Instagram's own app
  credentials and does not need a Facebook Page.
- **Instagram (linked to a Facebook Page)** reuses the Facebook app described
  above and publishes with the Page's token.

The composer offers both under **Settings → Channels → Connect → Instagram**.

### Instagram Login (standalone)

This path needs an Instagram app, not just the Facebook app ID. In the Meta app
dashboard open **Instagram → API setup with Instagram login → Business login
settings** and copy the **Instagram app ID** and **Instagram app secret**. Put
them in `.env`:

```dotenv
INSTAGRAM_CLIENT_ID=990602627938098
INSTAGRAM_CLIENT_SECRET=abcdef0123456789abcdef0123456789
INSTAGRAM_CLIENT_REDIRECT=https://your-host/accounts/instagram/callback
```

Add the same callback to the app's **OAuth redirect URIs**, then restart the
container. Scopes default to:

```
instagram_business_basic,instagram_business_content_publish,instagram_business_manage_insights,instagram_business_manage_comments
```

Override them with `INSTAGRAM_SCOPES` if your app does not offer one of them.
The deprecated `business_*` names are not used.

> The Instagram app ID is not always the Facebook app ID. Passing the Facebook
> app ID to Instagram's login endpoint makes Meta answer **"Invalid platform
> app"**; that error means the wrong credentials (or an app without the
> Instagram product) were configured, not that the account is broken.

#### Do I need a second Meta app?

Usually not. Open your existing app in the App Dashboard and look under
**Instagram → API setup**:

- If **API setup with Instagram login** is offered, the same app already has a
  separate **Instagram app ID** and **Instagram app secret** under **Business
  login settings**. Use those two values for `INSTAGRAM_CLIENT_ID` /
  `INSTAGRAM_CLIENT_SECRET`; no second app is needed.
- If only **API setup with Unified login** is offered, the app has no Instagram
  app ID at all. Meta no longer lets newly created apps add Instagram Login, so
  creating another app will not help. Use the **Instagram (linked to a Facebook
  Page)** method instead: with a system-user token the Instagram account is
  discovered directly and does not need a Page token. In practice that already
  connects an Instagram account without publishing through a Page.

`instagram_business_manage_insights` is optional: this build computes insights
locally, so publishing works without it.

Long-lived tokens last 60 days. This build refreshes them automatically when a
publish happens during the last week of their life, so a channel that keeps
publishing never has to be reconnected. A channel that stays idle for 60 days
must be reconnected.

### Instagram linked to a Facebook Page

This method reuses the Meta app and the same `FACEBOOK_CLIENT_ID` /
`FACEBOOK_CLIENT_SECRET`; there is no separate Instagram app ID involved.

1. In the Meta app, add **Facebook Login for Business** (or the existing
   **Facebook Login** product).
2. Add this exact **Valid OAuth Redirect URI**:
   `https://your-host/accounts/instagram-facebook/callback`
3. The configuration's permissions should include `pages_show_list`,
   `pages_read_engagement`, `business_management`, `instagram_basic` and
   `instagram_content_publish`. `public_profile` is granted implicitly by
   Facebook Login and does not appear in the configuration picker.
   `instagram_manage_insights` is optional and is not offered by every app or
   use case; this build computes insights locally and does not call
   Instagram's insights API, so the connection and publishing work without it.
4. Set `TRYPOST_PUBLIC_URL` to the public origin of this instance. Instagram
   fetches post media from `TRYPOST_PUBLIC_URL/storage/...`, so it must be
   reachable from the internet and must not be `localhost`.
5. Connect via **Settings → Channels → Connect → Instagram → Professional
   (linked to a Facebook Page) → Connect through Facebook**. The Instagram
   account must be Business or Creator and linked to a Facebook Page you
   administer.

### Facebook Login for Business / Unified Login

Newer Meta apps use **Facebook Login for Business** and reject an explicit
`scope=` list with `Invalid Scopes: ...`. They use a **Configuration** instead.
Create one under **Facebook Login for Business → Configurations**, select the
Instagram and Pages assets, and copy its **Configuration ID**. Then set:

```dotenv
INSTAGRAM_FACEBOOK_CONFIG_ID=1172184685459232
```

When this is set the OAuth dialog sends `config_id` (not `scope`), which also
enables **System-user access tokens** and **Unified Login**. In that mode:

- The code exchange returns a business system-user token that never expires.
- Accounts are discovered with `/me/assigned_instagram_accounts`, so the
  Instagram account does not need a page access token. This build uses the
  system-user token directly for publishing.
- The permissions come from the configuration. If the configuration does not
  include `instagram_manage_insights`, the connect flow still works; this build
  computes insights locally and does not call Instagram's insights API.
- Keep `INSTAGRAM_FACEBOOK_CONFIG_ID` empty to use the classic `scope=` flow
  for older apps that still accept it.

