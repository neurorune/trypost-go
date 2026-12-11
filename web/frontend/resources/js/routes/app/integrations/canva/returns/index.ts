import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\CanvaController::show
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
export const show = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/returns/{nonce}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::show
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
show.url = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions) => {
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

    return show.definition.url
            .replace('{nonce}', parsedArgs.nonce.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::show
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
show.get = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::show
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
show.head = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::show
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
const showForm = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::show
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
showForm.get = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::show
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
showForm.head = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

const returns = {
    show: Object.assign(show, show),
}

export default returns