import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults, validateParameters } from './../../wayfinder'
import invites from './invites'
import welcome48c681 from './welcome'
import referralSource from './referral-source'
import changelog from './changelog'
import billing from './billing'
import workspaces from './workspaces'
import social from './social'
import channels from './channels'
import discord from './discord'
import instagram from './instagram'
import pinterest from './pinterest'
import workspace from './workspace'
import insightsBd5eca from './insights'
import posts from './posts'
import members79483b from './members'
import signatures from './signatures'
import media from './media'
import integrations from './integrations'
import create from './create'
import labels from './labels'
import apiKeys from './api-keys'
import mcp from './mcp'
import tours from './tours'
import repurposes from './repurposes'
import webhooks from './webhooks'
import profile from './profile'
import settings from './settings'
import notifications from './notifications'
/**
* @see routes/app.php:91
* @route '/'
*/
export const home = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: home.url(options),
    method: 'get',
})

home.definition = {
    methods: ["get","head"],
    url: '/',
} satisfies RouteDefinition<["get","head"]>

/**
* @see routes/app.php:91
* @route '/'
*/
home.url = (options?: RouteQueryOptions) => {
    return home.definition.url + queryParams(options)
}

/**
* @see routes/app.php:91
* @route '/'
*/
home.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: home.url(options),
    method: 'get',
})

/**
* @see routes/app.php:91
* @route '/'
*/
home.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: home.url(options),
    method: 'head',
})

/**
* @see routes/app.php:91
* @route '/'
*/
const homeForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: home.url(options),
    method: 'get',
})

/**
* @see routes/app.php:91
* @route '/'
*/
homeForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: home.url(options),
    method: 'get',
})

/**
* @see routes/app.php:91
* @route '/'
*/
homeForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: home.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

home.form = homeForm

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
export const subscribe = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: subscribe.url(options),
    method: 'get',
})

subscribe.definition = {
    methods: ["get","head"],
    url: '/subscribe',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribe.url = (options?: RouteQueryOptions) => {
    return subscribe.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribe.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: subscribe.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribe.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: subscribe.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
const subscribeForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscribe.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribeForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscribe.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribeForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscribe.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

subscribe.form = subscribeForm

/**
* @see routes/app.php:96
* @route '/welcome'
*/
export const welcome = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: welcome.url(options),
    method: 'get',
})

welcome.definition = {
    methods: ["get","head"],
    url: '/welcome',
} satisfies RouteDefinition<["get","head"]>

/**
* @see routes/app.php:96
* @route '/welcome'
*/
welcome.url = (options?: RouteQueryOptions) => {
    return welcome.definition.url + queryParams(options)
}

/**
* @see routes/app.php:96
* @route '/welcome'
*/
welcome.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: welcome.url(options),
    method: 'get',
})

/**
* @see routes/app.php:96
* @route '/welcome'
*/
welcome.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: welcome.url(options),
    method: 'head',
})

/**
* @see routes/app.php:96
* @route '/welcome'
*/
const welcomeForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: welcome.url(options),
    method: 'get',
})

/**
* @see routes/app.php:96
* @route '/welcome'
*/
welcomeForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: welcome.url(options),
    method: 'get',
})

/**
* @see routes/app.php:96
* @route '/welcome'
*/
welcomeForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: welcome.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

welcome.form = welcomeForm

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
export const favicon = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: favicon.url(args, options),
    method: 'get',
})

favicon.definition = {
    methods: ["get","head"],
    url: '/favicon/{domain}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
favicon.url = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { domain: args }
    }

    if (Array.isArray(args)) {
        args = {
            domain: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        domain: args.domain,
    }

    return favicon.definition.url
            .replace('{domain}', parsedArgs.domain.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
favicon.get = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: favicon.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
favicon.head = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: favicon.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
const faviconForm = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: favicon.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
faviconForm.get = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: favicon.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
faviconForm.head = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: favicon.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

favicon.form = faviconForm

/**
* @see \App\Http\Controllers\App\InsightsController::insights
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
export const insights = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: insights.url(options),
    method: 'get',
})

insights.definition = {
    methods: ["get","head"],
    url: '/insights',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\InsightsController::insights
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
insights.url = (options?: RouteQueryOptions) => {
    return insights.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\InsightsController::insights
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
insights.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: insights.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::insights
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
insights.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: insights.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\InsightsController::insights
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
const insightsForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: insights.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::insights
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
insightsForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: insights.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::insights
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
insightsForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: insights.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

insights.form = insightsForm

/**
* @see \App\Http\Controllers\App\PostController::calendar
* @see app/Http/Controllers/App/PostController.php:55
* @route '/schedule/calendar/{view?}'
*/
export const calendar = (args?: { view?: string | number } | [view: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: calendar.url(args, options),
    method: 'get',
})

calendar.definition = {
    methods: ["get","head"],
    url: '/schedule/calendar/{view?}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostController::calendar
* @see app/Http/Controllers/App/PostController.php:55
* @route '/schedule/calendar/{view?}'
*/
calendar.url = (args?: { view?: string | number } | [view: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { view: args }
    }

    if (Array.isArray(args)) {
        args = {
            view: args[0],
        }
    }

    args = applyUrlDefaults(args)

    validateParameters(args, [
        "view",
    ])

    const parsedArgs = {
        view: args?.view,
    }

    return calendar.definition.url
            .replace('{view?}', parsedArgs.view?.toString() ?? '')
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::calendar
* @see app/Http/Controllers/App/PostController.php:55
* @route '/schedule/calendar/{view?}'
*/
calendar.get = (args?: { view?: string | number } | [view: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: calendar.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::calendar
* @see app/Http/Controllers/App/PostController.php:55
* @route '/schedule/calendar/{view?}'
*/
calendar.head = (args?: { view?: string | number } | [view: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: calendar.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostController::calendar
* @see app/Http/Controllers/App/PostController.php:55
* @route '/schedule/calendar/{view?}'
*/
const calendarForm = (args?: { view?: string | number } | [view: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: calendar.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::calendar
* @see app/Http/Controllers/App/PostController.php:55
* @route '/schedule/calendar/{view?}'
*/
calendarForm.get = (args?: { view?: string | number } | [view: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: calendar.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::calendar
* @see app/Http/Controllers/App/PostController.php:55
* @route '/schedule/calendar/{view?}'
*/
calendarForm.head = (args?: { view?: string | number } | [view: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: calendar.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

calendar.form = calendarForm

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::members
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
export const members = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: members.url(options),
    method: 'get',
})

members.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/members',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::members
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
members.url = (options?: RouteQueryOptions) => {
    return members.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::members
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
members.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: members.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::members
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
members.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: members.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::members
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
const membersForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: members.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::members
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
membersForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: members.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::members
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
membersForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: members.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

members.form = membersForm

const app = {
    invites: Object.assign(invites, invites),
    home: Object.assign(home, home),
    subscribe: Object.assign(subscribe, subscribe),
    welcome: Object.assign(welcome, welcome48c681),
    referralSource: Object.assign(referralSource, referralSource),
    changelog: Object.assign(changelog, changelog),
    billing: Object.assign(billing, billing),
    workspaces: Object.assign(workspaces, workspaces),
    social: Object.assign(social, social),
    channels: Object.assign(channels, channels),
    favicon: Object.assign(favicon, favicon),
    discord: Object.assign(discord, discord),
    instagram: Object.assign(instagram, instagram),
    pinterest: Object.assign(pinterest, pinterest),
    workspace: Object.assign(workspace, workspace),
    insights: Object.assign(insights, insightsBd5eca),
    posts: Object.assign(posts, posts),
    calendar: Object.assign(calendar, calendar),
    members: Object.assign(members, members79483b),
    signatures: Object.assign(signatures, signatures),
    media: Object.assign(media, media),
    integrations: Object.assign(integrations, integrations),
    create: Object.assign(create, create),
    labels: Object.assign(labels, labels),
    apiKeys: Object.assign(apiKeys, apiKeys),
    mcp: Object.assign(mcp, mcp),
    tours: Object.assign(tours, tours),
    repurposes: Object.assign(repurposes, repurposes),
    webhooks: Object.assign(webhooks, webhooks),
    profile: Object.assign(profile, profile),
    settings: Object.assign(settings, settings),
    notifications: Object.assign(notifications, notifications),
}

export default app