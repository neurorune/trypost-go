import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::connect
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:32
* @route '/connect/google-business'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/google-business',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::connect
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:32
* @route '/connect/google-business'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::connect
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:32
* @route '/connect/google-business'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::connect
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:32
* @route '/connect/google-business'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::connect
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:32
* @route '/connect/google-business'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::connect
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:32
* @route '/connect/google-business'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::connect
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:32
* @route '/connect/google-business'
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
* @see \App\Http\Controllers\Auth\GoogleBusinessController::callback
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:46
* @route '/accounts/google-business/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/google-business/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::callback
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:46
* @route '/accounts/google-business/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::callback
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:46
* @route '/accounts/google-business/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::callback
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:46
* @route '/accounts/google-business/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::callback
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:46
* @route '/accounts/google-business/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::callback
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:46
* @route '/accounts/google-business/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\GoogleBusinessController::callback
* @see app/Http/Controllers/Auth/GoogleBusinessController.php:46
* @route '/accounts/google-business/callback'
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

const googleBusiness = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default googleBusiness