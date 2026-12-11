import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
export const channels = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: channels.url(args, options),
    method: 'get',
})

channels.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/channels',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channels.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return channels.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channels.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: channels.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channels.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: channels.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
const channelsForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channelsForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channelsForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

channels.form = channelsForm

const DiscordController = { channels }

export default DiscordController