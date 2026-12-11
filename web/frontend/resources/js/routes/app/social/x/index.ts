import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\XController::connect
* @see app/Http/Controllers/Auth/XController.php:28
* @route '/connect/x'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/x',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\XController::connect
* @see app/Http/Controllers/Auth/XController.php:28
* @route '/connect/x'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\XController::connect
* @see app/Http/Controllers/Auth/XController.php:28
* @route '/connect/x'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\XController::connect
* @see app/Http/Controllers/Auth/XController.php:28
* @route '/connect/x'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\XController::connect
* @see app/Http/Controllers/Auth/XController.php:28
* @route '/connect/x'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\XController::connect
* @see app/Http/Controllers/Auth/XController.php:28
* @route '/connect/x'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\XController::connect
* @see app/Http/Controllers/Auth/XController.php:28
* @route '/connect/x'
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
* @see \App\Http\Controllers\Auth\XController::callback
* @see app/Http/Controllers/Auth/XController.php:39
* @route '/accounts/x/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/x/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\XController::callback
* @see app/Http/Controllers/Auth/XController.php:39
* @route '/accounts/x/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\XController::callback
* @see app/Http/Controllers/Auth/XController.php:39
* @route '/accounts/x/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\XController::callback
* @see app/Http/Controllers/Auth/XController.php:39
* @route '/accounts/x/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\XController::callback
* @see app/Http/Controllers/Auth/XController.php:39
* @route '/accounts/x/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\XController::callback
* @see app/Http/Controllers/Auth/XController.php:39
* @route '/accounts/x/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\XController::callback
* @see app/Http/Controllers/Auth/XController.php:39
* @route '/accounts/x/callback'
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

const x = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default x