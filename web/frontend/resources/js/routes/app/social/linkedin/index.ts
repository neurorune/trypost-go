import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\LinkedInController::connect
* @see app/Http/Controllers/Auth/LinkedInController.php:38
* @route '/connect/linkedin'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/linkedin',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\LinkedInController::connect
* @see app/Http/Controllers/Auth/LinkedInController.php:38
* @route '/connect/linkedin'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\LinkedInController::connect
* @see app/Http/Controllers/Auth/LinkedInController.php:38
* @route '/connect/linkedin'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::connect
* @see app/Http/Controllers/Auth/LinkedInController.php:38
* @route '/connect/linkedin'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::connect
* @see app/Http/Controllers/Auth/LinkedInController.php:38
* @route '/connect/linkedin'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::connect
* @see app/Http/Controllers/Auth/LinkedInController.php:38
* @route '/connect/linkedin'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::connect
* @see app/Http/Controllers/Auth/LinkedInController.php:38
* @route '/connect/linkedin'
*/
connectForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

connect.form = connectForm

/**
* @see \App\Http\Controllers\Auth\LinkedInController::callback
* @see app/Http/Controllers/Auth/LinkedInController.php:56
* @route '/accounts/linkedin/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/linkedin/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\LinkedInController::callback
* @see app/Http/Controllers/Auth/LinkedInController.php:56
* @route '/accounts/linkedin/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\LinkedInController::callback
* @see app/Http/Controllers/Auth/LinkedInController.php:56
* @route '/accounts/linkedin/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::callback
* @see app/Http/Controllers/Auth/LinkedInController.php:56
* @route '/accounts/linkedin/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::callback
* @see app/Http/Controllers/Auth/LinkedInController.php:56
* @route '/accounts/linkedin/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::callback
* @see app/Http/Controllers/Auth/LinkedInController.php:56
* @route '/accounts/linkedin/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\LinkedInController::callback
* @see app/Http/Controllers/Auth/LinkedInController.php:56
* @route '/accounts/linkedin/callback'
*/
callbackForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

callback.form = callbackForm

const linkedin = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default linkedin