import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\InstagramController::connect
* @see app/Http/Controllers/Auth/InstagramController.php:29
* @route '/connect/instagram'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/instagram',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\InstagramController::connect
* @see app/Http/Controllers/Auth/InstagramController.php:29
* @route '/connect/instagram'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\InstagramController::connect
* @see app/Http/Controllers/Auth/InstagramController.php:29
* @route '/connect/instagram'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::connect
* @see app/Http/Controllers/Auth/InstagramController.php:29
* @route '/connect/instagram'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::connect
* @see app/Http/Controllers/Auth/InstagramController.php:29
* @route '/connect/instagram'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::connect
* @see app/Http/Controllers/Auth/InstagramController.php:29
* @route '/connect/instagram'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::connect
* @see app/Http/Controllers/Auth/InstagramController.php:29
* @route '/connect/instagram'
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
* @see \App\Http\Controllers\Auth\InstagramController::callback
* @see app/Http/Controllers/Auth/InstagramController.php:47
* @route '/accounts/instagram/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/instagram/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\InstagramController::callback
* @see app/Http/Controllers/Auth/InstagramController.php:47
* @route '/accounts/instagram/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\InstagramController::callback
* @see app/Http/Controllers/Auth/InstagramController.php:47
* @route '/accounts/instagram/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::callback
* @see app/Http/Controllers/Auth/InstagramController.php:47
* @route '/accounts/instagram/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::callback
* @see app/Http/Controllers/Auth/InstagramController.php:47
* @route '/accounts/instagram/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::callback
* @see app/Http/Controllers/Auth/InstagramController.php:47
* @route '/accounts/instagram/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramController::callback
* @see app/Http/Controllers/Auth/InstagramController.php:47
* @route '/accounts/instagram/callback'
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

const instagram = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default instagram