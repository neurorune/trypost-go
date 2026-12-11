import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
import returns from './returns'
/**
* @see \App\Http\Controllers\App\GoogleMediaController::start
* @see app/Http/Controllers/App/GoogleMediaController.php:43
* @route '/integrations/google/start'
*/
export const start = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: start.url(options),
    method: 'get',
})

start.definition = {
    methods: ["get","head"],
    url: '/integrations/google/start',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\GoogleMediaController::start
* @see app/Http/Controllers/App/GoogleMediaController.php:43
* @route '/integrations/google/start'
*/
start.url = (options?: RouteQueryOptions) => {
    return start.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GoogleMediaController::start
* @see app/Http/Controllers/App/GoogleMediaController.php:43
* @route '/integrations/google/start'
*/
start.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: start.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::start
* @see app/Http/Controllers/App/GoogleMediaController.php:43
* @route '/integrations/google/start'
*/
start.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: start.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::start
* @see app/Http/Controllers/App/GoogleMediaController.php:43
* @route '/integrations/google/start'
*/
const startForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: start.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::start
* @see app/Http/Controllers/App/GoogleMediaController.php:43
* @route '/integrations/google/start'
*/
startForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: start.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::start
* @see app/Http/Controllers/App/GoogleMediaController.php:43
* @route '/integrations/google/start'
*/
startForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: start.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

start.form = startForm

/**
* @see \App\Http\Controllers\App\GoogleMediaController::callback
* @see app/Http/Controllers/App/GoogleMediaController.php:62
* @route '/integrations/google/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/integrations/google/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\GoogleMediaController::callback
* @see app/Http/Controllers/App/GoogleMediaController.php:62
* @route '/integrations/google/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GoogleMediaController::callback
* @see app/Http/Controllers/App/GoogleMediaController.php:62
* @route '/integrations/google/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::callback
* @see app/Http/Controllers/App/GoogleMediaController.php:62
* @route '/integrations/google/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::callback
* @see app/Http/Controllers/App/GoogleMediaController.php:62
* @route '/integrations/google/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::callback
* @see app/Http/Controllers/App/GoogleMediaController.php:62
* @route '/integrations/google/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::callback
* @see app/Http/Controllers/App/GoogleMediaController.php:62
* @route '/integrations/google/callback'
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

const google = {
    start: Object.assign(start, start),
    callback: Object.assign(callback, callback),
    returns: Object.assign(returns, returns),
}

export default google