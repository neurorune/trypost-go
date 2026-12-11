import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\YouTubeController::connect
* @see app/Http/Controllers/Auth/YouTubeController.php:31
* @route '/connect/youtube'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/youtube',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\YouTubeController::connect
* @see app/Http/Controllers/Auth/YouTubeController.php:31
* @route '/connect/youtube'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\YouTubeController::connect
* @see app/Http/Controllers/Auth/YouTubeController.php:31
* @route '/connect/youtube'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::connect
* @see app/Http/Controllers/Auth/YouTubeController.php:31
* @route '/connect/youtube'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::connect
* @see app/Http/Controllers/Auth/YouTubeController.php:31
* @route '/connect/youtube'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::connect
* @see app/Http/Controllers/Auth/YouTubeController.php:31
* @route '/connect/youtube'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::connect
* @see app/Http/Controllers/Auth/YouTubeController.php:31
* @route '/connect/youtube'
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
* @see \App\Http\Controllers\Auth\YouTubeController::callback
* @see app/Http/Controllers/Auth/YouTubeController.php:44
* @route '/accounts/youtube/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/youtube/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\YouTubeController::callback
* @see app/Http/Controllers/Auth/YouTubeController.php:44
* @route '/accounts/youtube/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\YouTubeController::callback
* @see app/Http/Controllers/Auth/YouTubeController.php:44
* @route '/accounts/youtube/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::callback
* @see app/Http/Controllers/Auth/YouTubeController.php:44
* @route '/accounts/youtube/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::callback
* @see app/Http/Controllers/Auth/YouTubeController.php:44
* @route '/accounts/youtube/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::callback
* @see app/Http/Controllers/Auth/YouTubeController.php:44
* @route '/accounts/youtube/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\YouTubeController::callback
* @see app/Http/Controllers/Auth/YouTubeController.php:44
* @route '/accounts/youtube/callback'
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

const youtube = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default youtube