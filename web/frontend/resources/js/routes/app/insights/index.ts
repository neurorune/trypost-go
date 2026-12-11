import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
import publications from './publications'
/**
* @see \App\Http\Controllers\App\InsightsController::download
* @see app/Http/Controllers/App/InsightsController.php:63
* @route '/insights/download/{format}'
*/
export const download = (args: { format: string | number } | [format: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: download.url(args, options),
    method: 'get',
})

download.definition = {
    methods: ["get","head"],
    url: '/insights/download/{format}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\InsightsController::download
* @see app/Http/Controllers/App/InsightsController.php:63
* @route '/insights/download/{format}'
*/
download.url = (args: { format: string | number } | [format: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { format: args }
    }

    if (Array.isArray(args)) {
        args = {
            format: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        format: args.format,
    }

    return download.definition.url
            .replace('{format}', parsedArgs.format.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\InsightsController::download
* @see app/Http/Controllers/App/InsightsController.php:63
* @route '/insights/download/{format}'
*/
download.get = (args: { format: string | number } | [format: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: download.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::download
* @see app/Http/Controllers/App/InsightsController.php:63
* @route '/insights/download/{format}'
*/
download.head = (args: { format: string | number } | [format: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: download.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\InsightsController::download
* @see app/Http/Controllers/App/InsightsController.php:63
* @route '/insights/download/{format}'
*/
const downloadForm = (args: { format: string | number } | [format: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: download.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::download
* @see app/Http/Controllers/App/InsightsController.php:63
* @route '/insights/download/{format}'
*/
downloadForm.get = (args: { format: string | number } | [format: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: download.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::download
* @see app/Http/Controllers/App/InsightsController.php:63
* @route '/insights/download/{format}'
*/
downloadForm.head = (args: { format: string | number } | [format: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: download.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

download.form = downloadForm

const insights = {
    download: Object.assign(download, download),
    publications: Object.assign(publications, publications),
}

export default insights