import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
import batch from './batch'
import recurrence from './recurrence'
import notes from './notes'
/**
* @see \App\Http\Controllers\Api\PostController::index
* @see app/Http/Controllers/Api/PostController.php:43
* @route '/api/posts'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/posts',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\PostController::index
* @see app/Http/Controllers/Api/PostController.php:43
* @route '/api/posts'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::index
* @see app/Http/Controllers/Api/PostController.php:43
* @route '/api/posts'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::index
* @see app/Http/Controllers/Api/PostController.php:43
* @route '/api/posts'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\PostController::index
* @see app/Http/Controllers/Api/PostController.php:43
* @route '/api/posts'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::index
* @see app/Http/Controllers/Api/PostController.php:43
* @route '/api/posts'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::index
* @see app/Http/Controllers/Api/PostController.php:43
* @route '/api/posts'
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
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:76
* @route '/api/posts'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/api/posts',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:76
* @route '/api/posts'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:76
* @route '/api/posts'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:76
* @route '/api/posts'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:76
* @route '/api/posts'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\Api\PostController::show
* @see app/Http/Controllers/Api/PostController.php:60
* @route '/api/posts/{post}'
*/
export const show = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/api/posts/{post}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\PostController::show
* @see app/Http/Controllers/Api/PostController.php:60
* @route '/api/posts/{post}'
*/
show.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return show.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::show
* @see app/Http/Controllers/Api/PostController.php:60
* @route '/api/posts/{post}'
*/
show.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::show
* @see app/Http/Controllers/Api/PostController.php:60
* @route '/api/posts/{post}'
*/
show.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\PostController::show
* @see app/Http/Controllers/Api/PostController.php:60
* @route '/api/posts/{post}'
*/
const showForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::show
* @see app/Http/Controllers/Api/PostController.php:60
* @route '/api/posts/{post}'
*/
showForm.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::show
* @see app/Http/Controllers/Api/PostController.php:60
* @route '/api/posts/{post}'
*/
showForm.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

/**
* @see \App\Http\Controllers\Api\PostController::update
* @see app/Http/Controllers/Api/PostController.php:119
* @route '/api/posts/{post}'
*/
export const update = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/api/posts/{post}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\PostController::update
* @see app/Http/Controllers/Api/PostController.php:119
* @route '/api/posts/{post}'
*/
update.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return update.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::update
* @see app/Http/Controllers/Api/PostController.php:119
* @route '/api/posts/{post}'
*/
update.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\PostController::update
* @see app/Http/Controllers/Api/PostController.php:119
* @route '/api/posts/{post}'
*/
const updateForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::update
* @see app/Http/Controllers/Api/PostController.php:119
* @route '/api/posts/{post}'
*/
updateForm.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

update.form = updateForm

/**
* @see \App\Http\Controllers\Api\PostController::destroy
* @see app/Http/Controllers/Api/PostController.php:142
* @route '/api/posts/{post}'
*/
export const destroy = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/api/posts/{post}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\Api\PostController::destroy
* @see app/Http/Controllers/Api/PostController.php:142
* @route '/api/posts/{post}'
*/
destroy.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return destroy.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::destroy
* @see app/Http/Controllers/Api/PostController.php:142
* @route '/api/posts/{post}'
*/
destroy.delete = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\Api\PostController::destroy
* @see app/Http/Controllers/Api/PostController.php:142
* @route '/api/posts/{post}'
*/
const destroyForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::destroy
* @see app/Http/Controllers/Api/PostController.php:142
* @route '/api/posts/{post}'
*/
destroyForm.delete = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

/**
* @see \App\Http\Controllers\Api\PostController::storeMedia
* @see app/Http/Controllers/Api/PostController.php:151
* @route '/api/posts/{post}/media'
*/
export const storeMedia = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeMedia.url(args, options),
    method: 'post',
})

storeMedia.definition = {
    methods: ["post"],
    url: '/api/posts/{post}/media',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\PostController::storeMedia
* @see app/Http/Controllers/Api/PostController.php:151
* @route '/api/posts/{post}/media'
*/
storeMedia.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return storeMedia.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::storeMedia
* @see app/Http/Controllers/Api/PostController.php:151
* @route '/api/posts/{post}/media'
*/
storeMedia.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeMedia.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::storeMedia
* @see app/Http/Controllers/Api/PostController.php:151
* @route '/api/posts/{post}/media'
*/
const storeMediaForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeMedia.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::storeMedia
* @see app/Http/Controllers/Api/PostController.php:151
* @route '/api/posts/{post}/media'
*/
storeMediaForm.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeMedia.url(args, options),
    method: 'post',
})

storeMedia.form = storeMediaForm

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUpload
* @see app/Http/Controllers/Api/PostController.php:170
* @route '/api/posts/{post}/media/from-upload'
*/
export const attachMediaFromUpload = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: attachMediaFromUpload.url(args, options),
    method: 'post',
})

attachMediaFromUpload.definition = {
    methods: ["post"],
    url: '/api/posts/{post}/media/from-upload',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUpload
* @see app/Http/Controllers/Api/PostController.php:170
* @route '/api/posts/{post}/media/from-upload'
*/
attachMediaFromUpload.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return attachMediaFromUpload.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUpload
* @see app/Http/Controllers/Api/PostController.php:170
* @route '/api/posts/{post}/media/from-upload'
*/
attachMediaFromUpload.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: attachMediaFromUpload.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUpload
* @see app/Http/Controllers/Api/PostController.php:170
* @route '/api/posts/{post}/media/from-upload'
*/
const attachMediaFromUploadForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: attachMediaFromUpload.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUpload
* @see app/Http/Controllers/Api/PostController.php:170
* @route '/api/posts/{post}/media/from-upload'
*/
attachMediaFromUploadForm.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: attachMediaFromUpload.url(args, options),
    method: 'post',
})

attachMediaFromUpload.form = attachMediaFromUploadForm

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUrl
* @see app/Http/Controllers/Api/PostController.php:185
* @route '/api/posts/{post}/media/from-url'
*/
export const attachMediaFromUrl = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: attachMediaFromUrl.url(args, options),
    method: 'post',
})

attachMediaFromUrl.definition = {
    methods: ["post"],
    url: '/api/posts/{post}/media/from-url',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUrl
* @see app/Http/Controllers/Api/PostController.php:185
* @route '/api/posts/{post}/media/from-url'
*/
attachMediaFromUrl.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return attachMediaFromUrl.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUrl
* @see app/Http/Controllers/Api/PostController.php:185
* @route '/api/posts/{post}/media/from-url'
*/
attachMediaFromUrl.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: attachMediaFromUrl.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUrl
* @see app/Http/Controllers/Api/PostController.php:185
* @route '/api/posts/{post}/media/from-url'
*/
const attachMediaFromUrlForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: attachMediaFromUrl.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::attachMediaFromUrl
* @see app/Http/Controllers/Api/PostController.php:185
* @route '/api/posts/{post}/media/from-url'
*/
attachMediaFromUrlForm.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: attachMediaFromUrl.url(args, options),
    method: 'post',
})

attachMediaFromUrl.form = attachMediaFromUrlForm

/**
* @see \App\Http\Controllers\Api\PostController::metrics
* @see app/Http/Controllers/Api/PostController.php:194
* @route '/api/posts/{post}/metrics'
*/
export const metrics = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: metrics.url(args, options),
    method: 'get',
})

metrics.definition = {
    methods: ["get","head"],
    url: '/api/posts/{post}/metrics',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\PostController::metrics
* @see app/Http/Controllers/Api/PostController.php:194
* @route '/api/posts/{post}/metrics'
*/
metrics.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return metrics.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::metrics
* @see app/Http/Controllers/Api/PostController.php:194
* @route '/api/posts/{post}/metrics'
*/
metrics.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: metrics.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::metrics
* @see app/Http/Controllers/Api/PostController.php:194
* @route '/api/posts/{post}/metrics'
*/
metrics.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: metrics.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\PostController::metrics
* @see app/Http/Controllers/Api/PostController.php:194
* @route '/api/posts/{post}/metrics'
*/
const metricsForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: metrics.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::metrics
* @see app/Http/Controllers/Api/PostController.php:194
* @route '/api/posts/{post}/metrics'
*/
metricsForm.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: metrics.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::metrics
* @see app/Http/Controllers/Api/PostController.php:194
* @route '/api/posts/{post}/metrics'
*/
metricsForm.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: metrics.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

metrics.form = metricsForm

/**
* @see \App\Http\Controllers\Api\PostController::preview
* @see app/Http/Controllers/Api/PostController.php:203
* @route '/api/posts/{post}/preview'
*/
export const preview = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: preview.url(args, options),
    method: 'get',
})

preview.definition = {
    methods: ["get","head"],
    url: '/api/posts/{post}/preview',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\PostController::preview
* @see app/Http/Controllers/Api/PostController.php:203
* @route '/api/posts/{post}/preview'
*/
preview.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return preview.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::preview
* @see app/Http/Controllers/Api/PostController.php:203
* @route '/api/posts/{post}/preview'
*/
preview.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: preview.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::preview
* @see app/Http/Controllers/Api/PostController.php:203
* @route '/api/posts/{post}/preview'
*/
preview.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: preview.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\PostController::preview
* @see app/Http/Controllers/Api/PostController.php:203
* @route '/api/posts/{post}/preview'
*/
const previewForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: preview.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::preview
* @see app/Http/Controllers/Api/PostController.php:203
* @route '/api/posts/{post}/preview'
*/
previewForm.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: preview.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PostController::preview
* @see app/Http/Controllers/Api/PostController.php:203
* @route '/api/posts/{post}/preview'
*/
previewForm.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: preview.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

preview.form = previewForm

/**
* @see \App\Http\Controllers\Api\PostApprovalController::approve
* @see app/Http/Controllers/Api/PostApprovalController.php:16
* @route '/api/posts/{post}/approve'
*/
export const approve = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: approve.url(args, options),
    method: 'post',
})

approve.definition = {
    methods: ["post"],
    url: '/api/posts/{post}/approve',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\PostApprovalController::approve
* @see app/Http/Controllers/Api/PostApprovalController.php:16
* @route '/api/posts/{post}/approve'
*/
approve.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return approve.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostApprovalController::approve
* @see app/Http/Controllers/Api/PostApprovalController.php:16
* @route '/api/posts/{post}/approve'
*/
approve.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: approve.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostApprovalController::approve
* @see app/Http/Controllers/Api/PostApprovalController.php:16
* @route '/api/posts/{post}/approve'
*/
const approveForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: approve.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostApprovalController::approve
* @see app/Http/Controllers/Api/PostApprovalController.php:16
* @route '/api/posts/{post}/approve'
*/
approveForm.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: approve.url(args, options),
    method: 'post',
})

approve.form = approveForm

/**
* @see \App\Http\Controllers\Api\PostApprovalController::reject
* @see app/Http/Controllers/Api/PostApprovalController.php:25
* @route '/api/posts/{post}/reject'
*/
export const reject = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: reject.url(args, options),
    method: 'post',
})

reject.definition = {
    methods: ["post"],
    url: '/api/posts/{post}/reject',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\PostApprovalController::reject
* @see app/Http/Controllers/Api/PostApprovalController.php:25
* @route '/api/posts/{post}/reject'
*/
reject.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return reject.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostApprovalController::reject
* @see app/Http/Controllers/Api/PostApprovalController.php:25
* @route '/api/posts/{post}/reject'
*/
reject.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: reject.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostApprovalController::reject
* @see app/Http/Controllers/Api/PostApprovalController.php:25
* @route '/api/posts/{post}/reject'
*/
const rejectForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reject.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostApprovalController::reject
* @see app/Http/Controllers/Api/PostApprovalController.php:25
* @route '/api/posts/{post}/reject'
*/
rejectForm.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reject.url(args, options),
    method: 'post',
})

reject.form = rejectForm

const posts = {
    index: Object.assign(index, index),
    batch: Object.assign(batch, batch),
    store: Object.assign(store, store),
    show: Object.assign(show, show),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
    recurrence: Object.assign(recurrence, recurrence),
    storeMedia: Object.assign(storeMedia, storeMedia),
    attachMediaFromUpload: Object.assign(attachMediaFromUpload, attachMediaFromUpload),
    attachMediaFromUrl: Object.assign(attachMediaFromUrl, attachMediaFromUrl),
    metrics: Object.assign(metrics, metrics),
    preview: Object.assign(preview, preview),
    notes: Object.assign(notes, notes),
    approve: Object.assign(approve, approve),
    reject: Object.assign(reject, reject),
}

export default posts