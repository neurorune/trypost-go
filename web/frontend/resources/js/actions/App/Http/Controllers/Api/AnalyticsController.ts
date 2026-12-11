import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/analytics',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
indexForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

/**
* @see \App\Http\Controllers\Api\AnalyticsController::showPublication
* @see app/Http/Controllers/Api/AnalyticsController.php:40
* @route '/api/analytics/publications/{publication}'
*/
export const showPublication = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: showPublication.url(args, options),
    method: 'get',
})

showPublication.definition = {
    methods: ["get","head"],
    url: '/api/analytics/publications/{publication}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\AnalyticsController::showPublication
* @see app/Http/Controllers/Api/AnalyticsController.php:40
* @route '/api/analytics/publications/{publication}'
*/
showPublication.url = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { publication: args }
    }

    if (Array.isArray(args)) {
        args = {
            publication: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        publication: args.publication,
    }

    return showPublication.definition.url
            .replace('{publication}', parsedArgs.publication.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\AnalyticsController::showPublication
* @see app/Http/Controllers/Api/AnalyticsController.php:40
* @route '/api/analytics/publications/{publication}'
*/
showPublication.get = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: showPublication.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::showPublication
* @see app/Http/Controllers/Api/AnalyticsController.php:40
* @route '/api/analytics/publications/{publication}'
*/
showPublication.head = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: showPublication.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::showPublication
* @see app/Http/Controllers/Api/AnalyticsController.php:40
* @route '/api/analytics/publications/{publication}'
*/
const showPublicationForm = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: showPublication.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::showPublication
* @see app/Http/Controllers/Api/AnalyticsController.php:40
* @route '/api/analytics/publications/{publication}'
*/
showPublicationForm.get = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: showPublication.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::showPublication
* @see app/Http/Controllers/Api/AnalyticsController.php:40
* @route '/api/analytics/publications/{publication}'
*/
showPublicationForm.head = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: showPublication.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

showPublication.form = showPublicationForm

const AnalyticsController = { index, showPublication }

export default AnalyticsController