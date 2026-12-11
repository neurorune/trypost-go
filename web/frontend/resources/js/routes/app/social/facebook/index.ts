import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\FacebookController::connect
* @see app/Http/Controllers/Auth/FacebookController.php:36
* @route '/connect/facebook'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/facebook',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\FacebookController::connect
* @see app/Http/Controllers/Auth/FacebookController.php:36
* @route '/connect/facebook'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\FacebookController::connect
* @see app/Http/Controllers/Auth/FacebookController.php:36
* @route '/connect/facebook'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::connect
* @see app/Http/Controllers/Auth/FacebookController.php:36
* @route '/connect/facebook'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::connect
* @see app/Http/Controllers/Auth/FacebookController.php:36
* @route '/connect/facebook'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::connect
* @see app/Http/Controllers/Auth/FacebookController.php:36
* @route '/connect/facebook'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::connect
* @see app/Http/Controllers/Auth/FacebookController.php:36
* @route '/connect/facebook'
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
* @see \App\Http\Controllers\Auth\FacebookController::callback
* @see app/Http/Controllers/Auth/FacebookController.php:57
* @route '/accounts/facebook/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/facebook/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\FacebookController::callback
* @see app/Http/Controllers/Auth/FacebookController.php:57
* @route '/accounts/facebook/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\FacebookController::callback
* @see app/Http/Controllers/Auth/FacebookController.php:57
* @route '/accounts/facebook/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::callback
* @see app/Http/Controllers/Auth/FacebookController.php:57
* @route '/accounts/facebook/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::callback
* @see app/Http/Controllers/Auth/FacebookController.php:57
* @route '/accounts/facebook/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::callback
* @see app/Http/Controllers/Auth/FacebookController.php:57
* @route '/accounts/facebook/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\FacebookController::callback
* @see app/Http/Controllers/Auth/FacebookController.php:57
* @route '/accounts/facebook/callback'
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

const facebook = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default facebook