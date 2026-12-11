import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::show
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
export const show = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/tiktok-creator-info',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::show
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
show.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return show.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::show
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
show.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::show
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
show.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::show
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
const showForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::show
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
showForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::show
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
showForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

const TikTokCreatorInfoController = { show }

export default TikTokCreatorInfoController