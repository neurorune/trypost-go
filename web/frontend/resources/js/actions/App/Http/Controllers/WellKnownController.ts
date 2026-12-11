import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\WellKnownController::__invoke
* @see app/Http/Controllers/WellKnownController.php:11
* @route '/.well-known/{file}'
*/
const WellKnownController = (args: { file: string | number } | [file: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: WellKnownController.url(args, options),
    method: 'get',
})

WellKnownController.definition = {
    methods: ["get","head"],
    url: '/.well-known/{file}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\WellKnownController::__invoke
* @see app/Http/Controllers/WellKnownController.php:11
* @route '/.well-known/{file}'
*/
WellKnownController.url = (args: { file: string | number } | [file: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { file: args }
    }

    if (Array.isArray(args)) {
        args = {
            file: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        file: args.file,
    }

    return WellKnownController.definition.url
            .replace('{file}', parsedArgs.file.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\WellKnownController::__invoke
* @see app/Http/Controllers/WellKnownController.php:11
* @route '/.well-known/{file}'
*/
WellKnownController.get = (args: { file: string | number } | [file: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: WellKnownController.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\WellKnownController::__invoke
* @see app/Http/Controllers/WellKnownController.php:11
* @route '/.well-known/{file}'
*/
WellKnownController.head = (args: { file: string | number } | [file: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: WellKnownController.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\WellKnownController::__invoke
* @see app/Http/Controllers/WellKnownController.php:11
* @route '/.well-known/{file}'
*/
const WellKnownControllerForm = (args: { file: string | number } | [file: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: WellKnownController.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\WellKnownController::__invoke
* @see app/Http/Controllers/WellKnownController.php:11
* @route '/.well-known/{file}'
*/
WellKnownControllerForm.get = (args: { file: string | number } | [file: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: WellKnownController.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\WellKnownController::__invoke
* @see app/Http/Controllers/WellKnownController.php:11
* @route '/.well-known/{file}'
*/
WellKnownControllerForm.head = (args: { file: string | number } | [file: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: WellKnownController.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

WellKnownController.form = WellKnownControllerForm

export default WellKnownController