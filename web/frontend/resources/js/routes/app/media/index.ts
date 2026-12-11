import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
import giphy from './giphy'
import unsplash from './unsplash'
import imports from './imports'
import googlePhotos from './google-photos'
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

/**
* @see \App\Http\Controllers\App\MediaFileController::file
* @see app/Http/Controllers/App/MediaFileController.php:22
* @route '/media/{media}/file'
*/
export const file = (args: { media: string | number | { id: string | number } } | [media: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: file.url(args, options),
    method: 'get',
})

file.definition = {
    methods: ["get","head"],
    url: '/media/{media}/file',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\MediaFileController::file
* @see app/Http/Controllers/App/MediaFileController.php:22
* @route '/media/{media}/file'
*/
file.url = (args: { media: string | number | { id: string | number } } | [media: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { media: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { media: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            media: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        media: typeof args.media === 'object'
        ? args.media.id
        : args.media,
    }

    return file.definition.url
            .replace('{media}', parsedArgs.media.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\MediaFileController::file
* @see app/Http/Controllers/App/MediaFileController.php:22
* @route '/media/{media}/file'
*/
file.get = (args: { media: string | number | { id: string | number } } | [media: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: file.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\MediaFileController::file
* @see app/Http/Controllers/App/MediaFileController.php:22
* @route '/media/{media}/file'
*/
file.head = (args: { media: string | number | { id: string | number } } | [media: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: file.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\MediaFileController::file
* @see app/Http/Controllers/App/MediaFileController.php:22
* @route '/media/{media}/file'
*/
const fileForm = (args: { media: string | number | { id: string | number } } | [media: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: file.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\MediaFileController::file
* @see app/Http/Controllers/App/MediaFileController.php:22
* @route '/media/{media}/file'
*/
fileForm.get = (args: { media: string | number | { id: string | number } } | [media: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: file.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\MediaFileController::file
* @see app/Http/Controllers/App/MediaFileController.php:22
* @route '/media/{media}/file'
*/
fileForm.head = (args: { media: string | number | { id: string | number } } | [media: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: file.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

file.form = fileForm

const media = {
    storeChunked: Object.assign(storeChunked, storeChunked),
    file: Object.assign(file, file),
    giphy: Object.assign(giphy, giphy),
    unsplash: Object.assign(unsplash, unsplash),
    imports: Object.assign(imports, imports),
    googlePhotos: Object.assign(googlePhotos, googlePhotos),
}

export default media