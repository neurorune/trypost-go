import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::connect
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:51
* @route '/connect/instagram-facebook'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/connect/instagram-facebook',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::connect
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:51
* @route '/connect/instagram-facebook'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::connect
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:51
* @route '/connect/instagram-facebook'
*/
connect.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::connect
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:51
* @route '/connect/instagram-facebook'
*/
connect.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::connect
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:51
* @route '/connect/instagram-facebook'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::connect
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:51
* @route '/connect/instagram-facebook'
*/
connectForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::connect
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:51
* @route '/connect/instagram-facebook'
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
* @see \App\Http\Controllers\Auth\InstagramFacebookController::callback
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:73
* @route '/accounts/instagram-facebook/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/accounts/instagram-facebook/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::callback
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:73
* @route '/accounts/instagram-facebook/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::callback
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:73
* @route '/accounts/instagram-facebook/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::callback
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:73
* @route '/accounts/instagram-facebook/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::callback
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:73
* @route '/accounts/instagram-facebook/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::callback
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:73
* @route '/accounts/instagram-facebook/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\InstagramFacebookController::callback
* @see app/Http/Controllers/Auth/InstagramFacebookController.php:73
* @route '/accounts/instagram-facebook/callback'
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

const instagramFacebook = {
    connect: Object.assign(connect, connect),
    callback: Object.assign(callback, callback),
}

export default instagramFacebook