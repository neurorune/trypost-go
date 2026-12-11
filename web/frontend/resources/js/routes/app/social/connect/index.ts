import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::show
* @see app/Http/Controllers/Auth/SocialConnectionController.php:21
* @route '/connect/{platform}/finish'
*/
export const show = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/connect/{platform}/finish',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::show
* @see app/Http/Controllers/Auth/SocialConnectionController.php:21
* @route '/connect/{platform}/finish'
*/
show.url = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { platform: args }
    }

    if (Array.isArray(args)) {
        args = {
            platform: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        platform: args.platform,
    }

    return show.definition.url
            .replace('{platform}', parsedArgs.platform.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::show
* @see app/Http/Controllers/Auth/SocialConnectionController.php:21
* @route '/connect/{platform}/finish'
*/
show.get = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::show
* @see app/Http/Controllers/Auth/SocialConnectionController.php:21
* @route '/connect/{platform}/finish'
*/
show.head = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::show
* @see app/Http/Controllers/Auth/SocialConnectionController.php:21
* @route '/connect/{platform}/finish'
*/
const showForm = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::show
* @see app/Http/Controllers/Auth/SocialConnectionController.php:21
* @route '/connect/{platform}/finish'
*/
showForm.get = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::show
* @see app/Http/Controllers/Auth/SocialConnectionController.php:21
* @route '/connect/{platform}/finish'
*/
showForm.head = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::finish
* @see app/Http/Controllers/Auth/SocialConnectionController.php:26
* @route '/connect/{platform}/finish'
*/
export const finish = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: finish.url(args, options),
    method: 'post',
})

finish.definition = {
    methods: ["post"],
    url: '/connect/{platform}/finish',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::finish
* @see app/Http/Controllers/Auth/SocialConnectionController.php:26
* @route '/connect/{platform}/finish'
*/
finish.url = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { platform: args }
    }

    if (Array.isArray(args)) {
        args = {
            platform: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        platform: args.platform,
    }

    return finish.definition.url
            .replace('{platform}', parsedArgs.platform.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::finish
* @see app/Http/Controllers/Auth/SocialConnectionController.php:26
* @route '/connect/{platform}/finish'
*/
finish.post = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: finish.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::finish
* @see app/Http/Controllers/Auth/SocialConnectionController.php:26
* @route '/connect/{platform}/finish'
*/
const finishForm = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: finish.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Auth\SocialConnectionController::finish
* @see app/Http/Controllers/Auth/SocialConnectionController.php:26
* @route '/connect/{platform}/finish'
*/
finishForm.post = (args: { platform: string | number } | [platform: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: finish.url(args, options),
    method: 'post',
})

finish.form = finishForm

const connect = {
    show: Object.assign(show, show),
    finish: Object.assign(finish, finish),
}

export default connect