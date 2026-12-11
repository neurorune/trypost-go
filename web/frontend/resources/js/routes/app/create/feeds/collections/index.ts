import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
export const show = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/create/feeds/collections/{rssFeedCollection}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
show.url = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { rssFeedCollection: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { rssFeedCollection: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            rssFeedCollection: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        rssFeedCollection: typeof args.rssFeedCollection === 'object'
        ? args.rssFeedCollection.id
        : args.rssFeedCollection,
    }

    return show.definition.url
            .replace('{rssFeedCollection}', parsedArgs.rssFeedCollection.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
show.get = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
show.head = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
const showForm = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
showForm.get = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
showForm.head = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

const collections = {
    show: Object.assign(show, show),
}

export default collections