import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
const MediaAltTextController = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: MediaAltTextController.url(options),
    method: 'post',
})

MediaAltTextController.definition = {
    methods: ["post"],
    url: '/posts/ai/alt-text',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
MediaAltTextController.url = (options?: RouteQueryOptions) => {
    return MediaAltTextController.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
MediaAltTextController.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: MediaAltTextController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
const MediaAltTextControllerForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: MediaAltTextController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
MediaAltTextControllerForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: MediaAltTextController.url(options),
    method: 'post',
})

MediaAltTextController.form = MediaAltTextControllerForm

export default MediaAltTextController