import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\TikTokController::connect
* @see app/Http/Controllers/Auth/TikTokController.php:33
* @route '/connect/tiktok'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/tiktok',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\TikTokController::connect
* @see app/Http/Controllers/Auth/TikTokController.php:33
* @route '/connect/tiktok'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\TikTokController::connect
* @see app/Http/Controllers/Auth/TikTokController.php:33
* @route '/connect/tiktok'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::connect
* @see app/Http/Controllers/Auth/TikTokController.php:33
* @route '/connect/tiktok'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::connect
* @see app/Http/Controllers/Auth/TikTokController.php:33
* @route '/connect/tiktok'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::connect
* @see app/Http/Controllers/Auth/TikTokController.php:33
* @route '/connect/tiktok'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::connect
* @see app/Http/Controllers/Auth/TikTokController.php:33
* @route '/connect/tiktok'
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
* @see \App\Http\Controllers\Auth\TikTokController::callback
* @see app/Http/Controllers/Auth/TikTokController.php:46
* @route '/accounts/tiktok/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/tiktok/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\TikTokController::callback
* @see app/Http/Controllers/Auth/TikTokController.php:46
* @route '/accounts/tiktok/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\TikTokController::callback
* @see app/Http/Controllers/Auth/TikTokController.php:46
* @route '/accounts/tiktok/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::callback
* @see app/Http/Controllers/Auth/TikTokController.php:46
* @route '/accounts/tiktok/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::callback
* @see app/Http/Controllers/Auth/TikTokController.php:46
* @route '/accounts/tiktok/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::callback
* @see app/Http/Controllers/Auth/TikTokController.php:46
* @route '/accounts/tiktok/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\TikTokController::callback
* @see app/Http/Controllers/Auth/TikTokController.php:46
* @route '/accounts/tiktok/callback'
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

const tiktok = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default tiktok