import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::show
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:40
* @route '/media/google-photos/sessions/{session}'
*/
export const show = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/media/google-photos/sessions/{session}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::show
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:40
* @route '/media/google-photos/sessions/{session}'
*/
show.url = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { session: args }
    }

    if (Array.isArray(args)) {
        args = {
            session: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        session: args.session,
    }

    return show.definition.url
            .replace('{session}', parsedArgs.session.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::show
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:40
* @route '/media/google-photos/sessions/{session}'
*/
show.get = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::show
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:40
* @route '/media/google-photos/sessions/{session}'
*/
show.head = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::show
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:40
* @route '/media/google-photos/sessions/{session}'
*/
const showForm = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::show
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:40
* @route '/media/google-photos/sessions/{session}'
*/
showForm.get = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::show
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:40
* @route '/media/google-photos/sessions/{session}'
*/
showForm.head = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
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
* @see \App\Http\Controllers\App\GooglePhotosSessionController::destroy
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:55
* @route '/media/google-photos/sessions/{session}'
*/
export const destroy = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/media/google-photos/sessions/{session}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::destroy
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:55
* @route '/media/google-photos/sessions/{session}'
*/
destroy.url = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { session: args }
    }

    if (Array.isArray(args)) {
        args = {
            session: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        session: args.session,
    }

    return destroy.definition.url
            .replace('{session}', parsedArgs.session.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::destroy
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:55
* @route '/media/google-photos/sessions/{session}'
*/
destroy.delete = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::destroy
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:55
* @route '/media/google-photos/sessions/{session}'
*/
const destroyForm = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\GooglePhotosSessionController::destroy
* @see app/Http/Controllers/App/GooglePhotosSessionController.php:55
* @route '/media/google-photos/sessions/{session}'
*/
destroyForm.delete = (args: { session: string | number } | [session: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const sessions = {
    show: Object.assign(show, show),
    destroy: Object.assign(destroy, destroy),
}

export default sessions