import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\ThreadsController::connect
* @see app/Http/Controllers/Auth/ThreadsController.php:29
* @route '/connect/threads'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/threads',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\ThreadsController::connect
* @see app/Http/Controllers/Auth/ThreadsController.php:29
* @route '/connect/threads'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\ThreadsController::connect
* @see app/Http/Controllers/Auth/ThreadsController.php:29
* @route '/connect/threads'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::connect
* @see app/Http/Controllers/Auth/ThreadsController.php:29
* @route '/connect/threads'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::connect
* @see app/Http/Controllers/Auth/ThreadsController.php:29
* @route '/connect/threads'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::connect
* @see app/Http/Controllers/Auth/ThreadsController.php:29
* @route '/connect/threads'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::connect
* @see app/Http/Controllers/Auth/ThreadsController.php:29
* @route '/connect/threads'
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
* @see \App\Http\Controllers\Auth\ThreadsController::callback
* @see app/Http/Controllers/Auth/ThreadsController.php:53
* @route '/accounts/threads/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/threads/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\ThreadsController::callback
* @see app/Http/Controllers/Auth/ThreadsController.php:53
* @route '/accounts/threads/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\ThreadsController::callback
* @see app/Http/Controllers/Auth/ThreadsController.php:53
* @route '/accounts/threads/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::callback
* @see app/Http/Controllers/Auth/ThreadsController.php:53
* @route '/accounts/threads/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::callback
* @see app/Http/Controllers/Auth/ThreadsController.php:53
* @route '/accounts/threads/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::callback
* @see app/Http/Controllers/Auth/ThreadsController.php:53
* @route '/accounts/threads/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\ThreadsController::callback
* @see app/Http/Controllers/Auth/ThreadsController.php:53
* @route '/accounts/threads/callback'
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

const threads = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default threads