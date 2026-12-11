import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::show
* @see app/Http/Controllers/Api/ChannelInsightsController.php:17
* @route '/api/channels/{account}/insights'
*/
export const show = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/api/channels/{account}/insights',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::show
* @see app/Http/Controllers/Api/ChannelInsightsController.php:17
* @route '/api/channels/{account}/insights'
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
* @see \App\Http\Controllers\Api\ChannelInsightsController::show
* @see app/Http/Controllers/Api/ChannelInsightsController.php:17
* @route '/api/channels/{account}/insights'
*/
show.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::show
* @see app/Http/Controllers/Api/ChannelInsightsController.php:17
* @route '/api/channels/{account}/insights'
*/
show.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::show
* @see app/Http/Controllers/Api/ChannelInsightsController.php:17
* @route '/api/channels/{account}/insights'
*/
const showForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::show
* @see app/Http/Controllers/Api/ChannelInsightsController.php:17
* @route '/api/channels/{account}/insights'
*/
showForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::show
* @see app/Http/Controllers/Api/ChannelInsightsController.php:17
* @route '/api/channels/{account}/insights'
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

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::publications
* @see app/Http/Controllers/Api/ChannelInsightsController.php:24
* @route '/api/channels/{account}/insights/publications'
*/
export const publications = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: publications.url(args, options),
    method: 'get',
})

publications.definition = {
    methods: ["get","head"],
    url: '/api/channels/{account}/insights/publications',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::publications
* @see app/Http/Controllers/Api/ChannelInsightsController.php:24
* @route '/api/channels/{account}/insights/publications'
*/
publications.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return publications.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::publications
* @see app/Http/Controllers/Api/ChannelInsightsController.php:24
* @route '/api/channels/{account}/insights/publications'
*/
publications.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: publications.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::publications
* @see app/Http/Controllers/Api/ChannelInsightsController.php:24
* @route '/api/channels/{account}/insights/publications'
*/
publications.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: publications.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::publications
* @see app/Http/Controllers/Api/ChannelInsightsController.php:24
* @route '/api/channels/{account}/insights/publications'
*/
const publicationsForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publications.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::publications
* @see app/Http/Controllers/Api/ChannelInsightsController.php:24
* @route '/api/channels/{account}/insights/publications'
*/
publicationsForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publications.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelInsightsController::publications
* @see app/Http/Controllers/Api/ChannelInsightsController.php:24
* @route '/api/channels/{account}/insights/publications'
*/
publicationsForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publications.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

publications.form = publicationsForm

const insights = {
    show: Object.assign(show, show),
    publications: Object.assign(publications, publications),
}

export default insights