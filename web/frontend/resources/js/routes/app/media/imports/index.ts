import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\MediaImportController::store
* @see app/Http/Controllers/App/MediaImportController.php:19
* @route '/media/imports'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/media/imports',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\MediaImportController::store
* @see app/Http/Controllers/App/MediaImportController.php:19
* @route '/media/imports'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\MediaImportController::store
* @see app/Http/Controllers/App/MediaImportController.php:19
* @route '/media/imports'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaImportController::store
* @see app/Http/Controllers/App/MediaImportController.php:19
* @route '/media/imports'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaImportController::store
* @see app/Http/Controllers/App/MediaImportController.php:19
* @route '/media/imports'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\MediaImportController::show
* @see app/Http/Controllers/App/MediaImportController.php:33
* @route '/media/imports/{import}'
*/
export const show = (args: { import: string | number } | [importParam: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/media/imports/{import}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\MediaImportController::show
* @see app/Http/Controllers/App/MediaImportController.php:33
* @route '/media/imports/{import}'
*/
show.url = (args: { import: string | number } | [importParam: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { import: args }
    }

    if (Array.isArray(args)) {
        args = {
            import: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        import: args.import,
    }

    return show.definition.url
            .replace('{import}', parsedArgs.import.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\MediaImportController::show
* @see app/Http/Controllers/App/MediaImportController.php:33
* @route '/media/imports/{import}'
*/
show.get = (args: { import: string | number } | [importParam: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\MediaImportController::show
* @see app/Http/Controllers/App/MediaImportController.php:33
* @route '/media/imports/{import}'
*/
show.head = (args: { import: string | number } | [importParam: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\MediaImportController::show
* @see app/Http/Controllers/App/MediaImportController.php:33
* @route '/media/imports/{import}'
*/
const showForm = (args: { import: string | number } | [importParam: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\MediaImportController::show
* @see app/Http/Controllers/App/MediaImportController.php:33
* @route '/media/imports/{import}'
*/
showForm.get = (args: { import: string | number } | [importParam: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\MediaImportController::show
* @see app/Http/Controllers/App/MediaImportController.php:33
* @route '/media/imports/{import}'
*/
showForm.head = (args: { import: string | number } | [importParam: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

const imports = {
    store: Object.assign(store, store),
    show: Object.assign(show, show),
}

export default imports