import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\InsightsController::details
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
export const details = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: details.url(args, options),
    method: 'get',
})

details.definition = {
    methods: ["get","head"],
    url: '/insights/publications/{publication}/details',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\InsightsController::details
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
details.url = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { publication: args }
    }

    if (Array.isArray(args)) {
        args = {
            publication: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        publication: args.publication,
    }

    return details.definition.url
            .replace('{publication}', parsedArgs.publication.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\InsightsController::details
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
details.get = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: details.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::details
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
details.head = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: details.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\InsightsController::details
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
const detailsForm = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: details.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::details
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
detailsForm.get = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: details.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::details
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
detailsForm.head = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: details.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

details.form = detailsForm

const publications = {
    details: Object.assign(details, details),
}

export default publications