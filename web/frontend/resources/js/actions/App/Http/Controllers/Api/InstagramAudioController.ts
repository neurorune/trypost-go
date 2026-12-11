import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\InstagramAudioController::index
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
export const index = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(args, options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/instagram-audio',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::index
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
index.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return index.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::index
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
index.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::index
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
index.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::index
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
const indexForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::index
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
indexForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::index
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
indexForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::show
* @see app/Http/Controllers/Api/InstagramAudioController.php:29
* @route '/api/social-accounts/{account}/instagram-audio/{audioId}'
*/
export const show = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/instagram-audio/{audioId}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::show
* @see app/Http/Controllers/Api/InstagramAudioController.php:29
* @route '/api/social-accounts/{account}/instagram-audio/{audioId}'
*/
show.url = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions) => {
    if (Array.isArray(args)) {
        args = {
            account: args[0],
            audioId: args[1],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
        audioId: args.audioId,
    }

    return show.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace('{audioId}', parsedArgs.audioId.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::show
* @see app/Http/Controllers/Api/InstagramAudioController.php:29
* @route '/api/social-accounts/{account}/instagram-audio/{audioId}'
*/
show.get = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::show
* @see app/Http/Controllers/Api/InstagramAudioController.php:29
* @route '/api/social-accounts/{account}/instagram-audio/{audioId}'
*/
show.head = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::show
* @see app/Http/Controllers/Api/InstagramAudioController.php:29
* @route '/api/social-accounts/{account}/instagram-audio/{audioId}'
*/
const showForm = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::show
* @see app/Http/Controllers/Api/InstagramAudioController.php:29
* @route '/api/social-accounts/{account}/instagram-audio/{audioId}'
*/
showForm.get = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::show
* @see app/Http/Controllers/Api/InstagramAudioController.php:29
* @route '/api/social-accounts/{account}/instagram-audio/{audioId}'
*/
showForm.head = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

const InstagramAudioController = { index, show }

export default InstagramAudioController