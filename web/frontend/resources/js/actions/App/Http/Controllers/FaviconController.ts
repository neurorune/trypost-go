import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
const FaviconController = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: FaviconController.url(args, options),
    method: 'get',
})

FaviconController.definition = {
    methods: ["get","head"],
    url: '/favicon/{domain}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
FaviconController.url = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions) => {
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

    return FaviconController.definition.url
            .replace('{domain}', parsedArgs.domain.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
FaviconController.get = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: FaviconController.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
FaviconController.head = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: FaviconController.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
const FaviconControllerForm = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: FaviconController.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
FaviconControllerForm.get = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: FaviconController.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\FaviconController::__invoke
* @see app/Http/Controllers/FaviconController.php:17
* @route '/favicon/{domain}'
*/
FaviconControllerForm.head = (args: { domain: string | number } | [domain: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: FaviconController.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

FaviconController.form = FaviconControllerForm

export default FaviconController