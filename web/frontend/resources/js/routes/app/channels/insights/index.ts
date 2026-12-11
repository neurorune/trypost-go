import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ChannelController::download
* @see app/Http/Controllers/App/ChannelController.php:249
* @route '/channels/{account}/insights/download/{format}'
*/
export const download = (args: { account: string | number | { id: string | number }, format: string | number } | [account: string | number | { id: string | number }, format: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: download.url(args, options),
    method: 'get',
})

download.definition = {
    methods: ["get","head"],
    url: '/channels/{account}/insights/download/{format}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::download
* @see app/Http/Controllers/App/ChannelController.php:249
* @route '/channels/{account}/insights/download/{format}'
*/
download.url = (args: { account: string | number | { id: string | number }, format: string | number } | [account: string | number | { id: string | number }, format: string | number ], options?: RouteQueryOptions) => {
    if (Array.isArray(args)) {
        args = {
            account: args[0],
            format: args[1],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
        format: args.format,
    }

    return download.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace('{format}', parsedArgs.format.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::download
* @see app/Http/Controllers/App/ChannelController.php:249
* @route '/channels/{account}/insights/download/{format}'
*/
download.get = (args: { account: string | number | { id: string | number }, format: string | number } | [account: string | number | { id: string | number }, format: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: download.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::download
* @see app/Http/Controllers/App/ChannelController.php:249
* @route '/channels/{account}/insights/download/{format}'
*/
download.head = (args: { account: string | number | { id: string | number }, format: string | number } | [account: string | number | { id: string | number }, format: string | number ], options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: download.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::download
* @see app/Http/Controllers/App/ChannelController.php:249
* @route '/channels/{account}/insights/download/{format}'
*/
const downloadForm = (args: { account: string | number | { id: string | number }, format: string | number } | [account: string | number | { id: string | number }, format: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: download.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::download
* @see app/Http/Controllers/App/ChannelController.php:249
* @route '/channels/{account}/insights/download/{format}'
*/
downloadForm.get = (args: { account: string | number | { id: string | number }, format: string | number } | [account: string | number | { id: string | number }, format: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: download.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::download
* @see app/Http/Controllers/App/ChannelController.php:249
* @route '/channels/{account}/insights/download/{format}'
*/
downloadForm.head = (args: { account: string | number | { id: string | number }, format: string | number } | [account: string | number | { id: string | number }, format: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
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
}

export default insights