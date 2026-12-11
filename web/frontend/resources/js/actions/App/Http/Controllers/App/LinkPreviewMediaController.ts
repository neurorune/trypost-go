import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
const LinkPreviewMediaController = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: LinkPreviewMediaController.url(options),
    method: 'post',
})

LinkPreviewMediaController.definition = {
    methods: ["post"],
    url: '/posts/link-preview/media',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
LinkPreviewMediaController.url = (options?: RouteQueryOptions) => {
    return LinkPreviewMediaController.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
LinkPreviewMediaController.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: LinkPreviewMediaController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
const LinkPreviewMediaControllerForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: LinkPreviewMediaController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
LinkPreviewMediaControllerForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: LinkPreviewMediaController.url(options),
    method: 'post',
})

LinkPreviewMediaController.form = LinkPreviewMediaControllerForm

export default LinkPreviewMediaController