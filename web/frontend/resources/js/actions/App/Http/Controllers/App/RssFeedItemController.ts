import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\RssFeedItemController::importImage
* @see app/Http/Controllers/App/RssFeedItemController.php:16
* @route '/create/feed-items/{rssFeedItem}/import-image'
*/
export const importImage = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: importImage.url(args, options),
    method: 'post',
})

importImage.definition = {
    methods: ["post"],
    url: '/create/feed-items/{rssFeedItem}/import-image',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\RssFeedItemController::importImage
* @see app/Http/Controllers/App/RssFeedItemController.php:16
* @route '/create/feed-items/{rssFeedItem}/import-image'
*/
importImage.url = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { rssFeedItem: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { rssFeedItem: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            rssFeedItem: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        rssFeedItem: typeof args.rssFeedItem === 'object'
        ? args.rssFeedItem.id
        : args.rssFeedItem,
    }

    return importImage.definition.url
            .replace('{rssFeedItem}', parsedArgs.rssFeedItem.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedItemController::importImage
* @see app/Http/Controllers/App/RssFeedItemController.php:16
* @route '/create/feed-items/{rssFeedItem}/import-image'
*/
importImage.post = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: importImage.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedItemController::importImage
* @see app/Http/Controllers/App/RssFeedItemController.php:16
* @route '/create/feed-items/{rssFeedItem}/import-image'
*/
const importImageForm = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: importImage.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedItemController::importImage
* @see app/Http/Controllers/App/RssFeedItemController.php:16
* @route '/create/feed-items/{rssFeedItem}/import-image'
*/
importImageForm.post = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: importImage.url(args, options),
    method: 'post',
})

importImage.form = importImageForm

/**
* @see \App\Http\Controllers\App\RssFeedItemController::saveAsIdea
* @see app/Http/Controllers/App/RssFeedItemController.php:25
* @route '/create/feed-items/{rssFeedItem}/idea'
*/
export const saveAsIdea = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: saveAsIdea.url(args, options),
    method: 'post',
})

saveAsIdea.definition = {
    methods: ["post"],
    url: '/create/feed-items/{rssFeedItem}/idea',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\RssFeedItemController::saveAsIdea
* @see app/Http/Controllers/App/RssFeedItemController.php:25
* @route '/create/feed-items/{rssFeedItem}/idea'
*/
saveAsIdea.url = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { rssFeedItem: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { rssFeedItem: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            rssFeedItem: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        rssFeedItem: typeof args.rssFeedItem === 'object'
        ? args.rssFeedItem.id
        : args.rssFeedItem,
    }

    return saveAsIdea.definition.url
            .replace('{rssFeedItem}', parsedArgs.rssFeedItem.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedItemController::saveAsIdea
* @see app/Http/Controllers/App/RssFeedItemController.php:25
* @route '/create/feed-items/{rssFeedItem}/idea'
*/
saveAsIdea.post = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: saveAsIdea.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedItemController::saveAsIdea
* @see app/Http/Controllers/App/RssFeedItemController.php:25
* @route '/create/feed-items/{rssFeedItem}/idea'
*/
const saveAsIdeaForm = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: saveAsIdea.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedItemController::saveAsIdea
* @see app/Http/Controllers/App/RssFeedItemController.php:25
* @route '/create/feed-items/{rssFeedItem}/idea'
*/
saveAsIdeaForm.post = (args: { rssFeedItem: string | number | { id: string | number } } | [rssFeedItem: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: saveAsIdea.url(args, options),
    method: 'post',
})

saveAsIdea.form = saveAsIdeaForm

const RssFeedItemController = { importImage, saveAsIdea }

export default RssFeedItemController