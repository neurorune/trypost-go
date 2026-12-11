import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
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

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
export const claim = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: claim.url(args, options),
    method: 'post',
})

claim.definition = {
    methods: ["post"],
    url: '/integrations/google/returns/{nonce}',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
claim.url = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { nonce: args }
    }

    if (Array.isArray(args)) {
        args = {
            nonce: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        nonce: args.nonce,
    }

    return claim.definition.url
            .replace('{nonce}', parsedArgs.nonce.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
claim.post = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: claim.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
const claimForm = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: claim.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
claimForm.post = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: claim.url(args, options),
    method: 'post',
})

claim.form = claimForm

const GoogleMediaController = { start, callback, claim }

export default GoogleMediaController