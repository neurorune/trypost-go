import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\MediaUploadController::storeChunked
* @see app/Http/Controllers/App/MediaUploadController.php:18
* @route '/media/chunked'
*/
export const storeChunked = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeChunked.url(options),
    method: 'post',
})

storeChunked.definition = {
    methods: ["post"],
    url: '/media/chunked',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\MediaUploadController::storeChunked
* @see app/Http/Controllers/App/MediaUploadController.php:18
* @route '/media/chunked'
*/
storeChunked.url = (options?: RouteQueryOptions) => {
    return storeChunked.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\MediaUploadController::storeChunked
* @see app/Http/Controllers/App/MediaUploadController.php:18
* @route '/media/chunked'
*/
storeChunked.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeChunked.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaUploadController::storeChunked
* @see app/Http/Controllers/App/MediaUploadController.php:18
* @route '/media/chunked'
*/
const storeChunkedForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeChunked.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaUploadController::storeChunked
* @see app/Http/Controllers/App/MediaUploadController.php:18
* @route '/media/chunked'
*/
storeChunkedForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeChunked.url(options),
    method: 'post',
})

storeChunked.form = storeChunkedForm

const MediaUploadController = { storeChunked }

export default MediaUploadController