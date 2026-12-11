import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\InstagramAudioController::index
* @see app/Http/Controllers/App/InstagramAudioController.php:24
* @route '/instagram/accounts/{account}/audio'
*/
export const index = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(args, options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/instagram/accounts/{account}/audio',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\InstagramAudioController::index
* @see app/Http/Controllers/App/InstagramAudioController.php:24
* @route '/instagram/accounts/{account}/audio'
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
* @see \App\Http\Controllers\App\InstagramAudioController::index
* @see app/Http/Controllers/App/InstagramAudioController.php:24
* @route '/instagram/accounts/{account}/audio'
*/
index.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::index
* @see app/Http/Controllers/App/InstagramAudioController.php:24
* @route '/instagram/accounts/{account}/audio'
*/
index.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::index
* @see app/Http/Controllers/App/InstagramAudioController.php:24
* @route '/instagram/accounts/{account}/audio'
*/
const indexForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::index
* @see app/Http/Controllers/App/InstagramAudioController.php:24
* @route '/instagram/accounts/{account}/audio'
*/
indexForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::index
* @see app/Http/Controllers/App/InstagramAudioController.php:24
* @route '/instagram/accounts/{account}/audio'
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
* @see \App\Http\Controllers\App\InstagramAudioController::show
* @see app/Http/Controllers/App/InstagramAudioController.php:33
* @route '/instagram/accounts/{account}/audio/{audioId}'
*/
export const show = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/instagram/accounts/{account}/audio/{audioId}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\InstagramAudioController::show
* @see app/Http/Controllers/App/InstagramAudioController.php:33
* @route '/instagram/accounts/{account}/audio/{audioId}'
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
* @see \App\Http\Controllers\App\InstagramAudioController::show
* @see app/Http/Controllers/App/InstagramAudioController.php:33
* @route '/instagram/accounts/{account}/audio/{audioId}'
*/
show.get = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::show
* @see app/Http/Controllers/App/InstagramAudioController.php:33
* @route '/instagram/accounts/{account}/audio/{audioId}'
*/
show.head = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::show
* @see app/Http/Controllers/App/InstagramAudioController.php:33
* @route '/instagram/accounts/{account}/audio/{audioId}'
*/
const showForm = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::show
* @see app/Http/Controllers/App/InstagramAudioController.php:33
* @route '/instagram/accounts/{account}/audio/{audioId}'
*/
showForm.get = (args: { account: string | number | { id: string | number }, audioId: string | number } | [account: string | number | { id: string | number }, audioId: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InstagramAudioController::show
* @see app/Http/Controllers/App/InstagramAudioController.php:33
* @route '/instagram/accounts/{account}/audio/{audioId}'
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

const audio = {
    index: Object.assign(index, index),
    show: Object.assign(show, show),
}

export default audio