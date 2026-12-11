import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\InsightsController::index
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/insights',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\InsightsController::index
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\InsightsController::index
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::index
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\InsightsController::index
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::index
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::index
* @see app/Http/Controllers/App/InsightsController.php:28
* @route '/insights'
*/
indexForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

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

/**
* @see \App\Http\Controllers\App\InsightsController::publication
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
export const publication = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: publication.url(args, options),
    method: 'get',
})

publication.definition = {
    methods: ["get","head"],
    url: '/insights/publications/{publication}/details',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\InsightsController::publication
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
publication.url = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions) => {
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

    return publication.definition.url
            .replace('{publication}', parsedArgs.publication.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\InsightsController::publication
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
publication.get = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: publication.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::publication
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
publication.head = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: publication.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\InsightsController::publication
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
const publicationForm = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publication.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::publication
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
publicationForm.get = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publication.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\InsightsController::publication
* @see app/Http/Controllers/App/InsightsController.php:91
* @route '/insights/publications/{publication}/details'
*/
publicationForm.head = (args: { publication: string | number } | [publication: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publication.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

publication.form = publicationForm

const InsightsController = { index, download, publication }

export default InsightsController