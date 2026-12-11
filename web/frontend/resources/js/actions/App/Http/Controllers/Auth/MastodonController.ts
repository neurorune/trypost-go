import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\MastodonController::connect
* @see app/Http/Controllers/Auth/MastodonController.php:31
* @route '/connect/mastodon'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/mastodon',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\MastodonController::connect
* @see app/Http/Controllers/Auth/MastodonController.php:31
* @route '/connect/mastodon'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\MastodonController::connect
* @see app/Http/Controllers/Auth/MastodonController.php:31
* @route '/connect/mastodon'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::connect
* @see app/Http/Controllers/Auth/MastodonController.php:31
* @route '/connect/mastodon'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::connect
* @see app/Http/Controllers/Auth/MastodonController.php:31
* @route '/connect/mastodon'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::connect
* @see app/Http/Controllers/Auth/MastodonController.php:31
* @route '/connect/mastodon'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::connect
* @see app/Http/Controllers/Auth/MastodonController.php:31
* @route '/connect/mastodon'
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
* @see \App\Http\Controllers\Auth\MastodonController::authorizeInstance
* @see app/Http/Controllers/Auth/MastodonController.php:50
* @route '/connect/mastodon'
*/
export const authorizeInstance = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: authorizeInstance.url(options),
    method: 'post',
})

authorizeInstance.definition = {
    methods: ["post"],
    url: '/connect/mastodon',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Auth\MastodonController::authorizeInstance
* @see app/Http/Controllers/Auth/MastodonController.php:50
* @route '/connect/mastodon'
*/
authorizeInstance.url = (options?: RouteQueryOptions) => {
    return authorizeInstance.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\MastodonController::authorizeInstance
* @see app/Http/Controllers/Auth/MastodonController.php:50
* @route '/connect/mastodon'
*/
authorizeInstance.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: authorizeInstance.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::authorizeInstance
* @see app/Http/Controllers/Auth/MastodonController.php:50
* @route '/connect/mastodon'
*/
const authorizeInstanceForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: authorizeInstance.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::authorizeInstance
* @see app/Http/Controllers/Auth/MastodonController.php:50
* @route '/connect/mastodon'
*/
authorizeInstanceForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: authorizeInstance.url(options),
    method: 'post',
})

authorizeInstance.form = authorizeInstanceForm

/**
* @see \App\Http\Controllers\Auth\MastodonController::callback
* @see app/Http/Controllers/Auth/MastodonController.php:131
* @route '/accounts/mastodon/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/mastodon/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\MastodonController::callback
* @see app/Http/Controllers/Auth/MastodonController.php:131
* @route '/accounts/mastodon/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\MastodonController::callback
* @see app/Http/Controllers/Auth/MastodonController.php:131
* @route '/accounts/mastodon/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::callback
* @see app/Http/Controllers/Auth/MastodonController.php:131
* @route '/accounts/mastodon/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::callback
* @see app/Http/Controllers/Auth/MastodonController.php:131
* @route '/accounts/mastodon/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::callback
* @see app/Http/Controllers/Auth/MastodonController.php:131
* @route '/accounts/mastodon/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\MastodonController::callback
* @see app/Http/Controllers/Auth/MastodonController.php:131
* @route '/accounts/mastodon/callback'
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

const MastodonController = { connect, authorizeInstance, callback }

export default MastodonController