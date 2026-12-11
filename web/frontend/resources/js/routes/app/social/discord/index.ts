import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\DiscordController::connect
* @see app/Http/Controllers/Auth/DiscordController.php:18
* @route '/connect/discord'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/discord',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\DiscordController::connect
* @see app/Http/Controllers/Auth/DiscordController.php:18
* @route '/connect/discord'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\DiscordController::connect
* @see app/Http/Controllers/Auth/DiscordController.php:18
* @route '/connect/discord'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::connect
* @see app/Http/Controllers/Auth/DiscordController.php:18
* @route '/connect/discord'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::connect
* @see app/Http/Controllers/Auth/DiscordController.php:18
* @route '/connect/discord'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::connect
* @see app/Http/Controllers/Auth/DiscordController.php:18
* @route '/connect/discord'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::connect
* @see app/Http/Controllers/Auth/DiscordController.php:18
* @route '/connect/discord'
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
* @see \App\Http\Controllers\Auth\DiscordController::callback
* @see app/Http/Controllers/Auth/DiscordController.php:29
* @route '/accounts/discord/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/discord/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\DiscordController::callback
* @see app/Http/Controllers/Auth/DiscordController.php:29
* @route '/accounts/discord/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\DiscordController::callback
* @see app/Http/Controllers/Auth/DiscordController.php:29
* @route '/accounts/discord/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::callback
* @see app/Http/Controllers/Auth/DiscordController.php:29
* @route '/accounts/discord/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::callback
* @see app/Http/Controllers/Auth/DiscordController.php:29
* @route '/accounts/discord/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::callback
* @see app/Http/Controllers/Auth/DiscordController.php:29
* @route '/accounts/discord/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\DiscordController::callback
* @see app/Http/Controllers/Auth/DiscordController.php:29
* @route '/accounts/discord/callback'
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

const discord = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default discord