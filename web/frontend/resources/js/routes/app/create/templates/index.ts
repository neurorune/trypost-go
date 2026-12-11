import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
import library from './library'
/**
* @see \App\Http\Controllers\App\PostTemplateController::index
* @see app/Http/Controllers/App/PostTemplateController.php:29
* @route '/create/templates'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/create/templates',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostTemplateController::index
* @see app/Http/Controllers/App/PostTemplateController.php:29
* @route '/create/templates'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostTemplateController::index
* @see app/Http/Controllers/App/PostTemplateController.php:29
* @route '/create/templates'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::index
* @see app/Http/Controllers/App/PostTemplateController.php:29
* @route '/create/templates'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::index
* @see app/Http/Controllers/App/PostTemplateController.php:29
* @route '/create/templates'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::index
* @see app/Http/Controllers/App/PostTemplateController.php:29
* @route '/create/templates'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::index
* @see app/Http/Controllers/App/PostTemplateController.php:29
* @route '/create/templates'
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
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
export const picker = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: picker.url(options),
    method: 'get',
})

picker.definition = {
    methods: ["get","head"],
    url: '/create/templates/picker',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
picker.url = (options?: RouteQueryOptions) => {
    return picker.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
picker.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: picker.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
picker.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: picker.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
const pickerForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: picker.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
pickerForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: picker.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
pickerForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: picker.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

picker.form = pickerForm

/**
* @see \App\Http\Controllers\App\PostTemplateController::store
* @see app/Http/Controllers/App/PostTemplateController.php:36
* @route '/create/templates'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/create/templates',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\PostTemplateController::store
* @see app/Http/Controllers/App/PostTemplateController.php:36
* @route '/create/templates'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostTemplateController::store
* @see app/Http/Controllers/App/PostTemplateController.php:36
* @route '/create/templates'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::store
* @see app/Http/Controllers/App/PostTemplateController.php:36
* @route '/create/templates'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::store
* @see app/Http/Controllers/App/PostTemplateController.php:36
* @route '/create/templates'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\PostTemplateController::update
* @see app/Http/Controllers/App/PostTemplateController.php:43
* @route '/create/templates/{postTemplate}'
*/
export const update = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/create/templates/{postTemplate}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\PostTemplateController::update
* @see app/Http/Controllers/App/PostTemplateController.php:43
* @route '/create/templates/{postTemplate}'
*/
update.url = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { postTemplate: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { postTemplate: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            postTemplate: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        postTemplate: typeof args.postTemplate === 'object'
        ? args.postTemplate.id
        : args.postTemplate,
    }

    return update.definition.url
            .replace('{postTemplate}', parsedArgs.postTemplate.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostTemplateController::update
* @see app/Http/Controllers/App/PostTemplateController.php:43
* @route '/create/templates/{postTemplate}'
*/
update.put = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::update
* @see app/Http/Controllers/App/PostTemplateController.php:43
* @route '/create/templates/{postTemplate}'
*/
const updateForm = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::update
* @see app/Http/Controllers/App/PostTemplateController.php:43
* @route '/create/templates/{postTemplate}'
*/
updateForm.put = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\App\PostTemplateController::destroy
* @see app/Http/Controllers/App/PostTemplateController.php:50
* @route '/create/templates/{postTemplate}'
*/
export const destroy = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/create/templates/{postTemplate}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\PostTemplateController::destroy
* @see app/Http/Controllers/App/PostTemplateController.php:50
* @route '/create/templates/{postTemplate}'
*/
destroy.url = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { postTemplate: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { postTemplate: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            postTemplate: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        postTemplate: typeof args.postTemplate === 'object'
        ? args.postTemplate.id
        : args.postTemplate,
    }

    return destroy.definition.url
            .replace('{postTemplate}', parsedArgs.postTemplate.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostTemplateController::destroy
* @see app/Http/Controllers/App/PostTemplateController.php:50
* @route '/create/templates/{postTemplate}'
*/
destroy.delete = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::destroy
* @see app/Http/Controllers/App/PostTemplateController.php:50
* @route '/create/templates/{postTemplate}'
*/
const destroyForm = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::destroy
* @see app/Http/Controllers/App/PostTemplateController.php:50
* @route '/create/templates/{postTemplate}'
*/
destroyForm.delete = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\App\PostTemplateController::duplicate
* @see app/Http/Controllers/App/PostTemplateController.php:59
* @route '/create/templates/{postTemplate}/duplicate'
*/
export const duplicate = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

duplicate.definition = {
    methods: ["post"],
    url: '/create/templates/{postTemplate}/duplicate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\PostTemplateController::duplicate
* @see app/Http/Controllers/App/PostTemplateController.php:59
* @route '/create/templates/{postTemplate}/duplicate'
*/
duplicate.url = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { postTemplate: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { postTemplate: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            postTemplate: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        postTemplate: typeof args.postTemplate === 'object'
        ? args.postTemplate.id
        : args.postTemplate,
    }

    return duplicate.definition.url
            .replace('{postTemplate}', parsedArgs.postTemplate.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostTemplateController::duplicate
* @see app/Http/Controllers/App/PostTemplateController.php:59
* @route '/create/templates/{postTemplate}/duplicate'
*/
duplicate.post = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::duplicate
* @see app/Http/Controllers/App/PostTemplateController.php:59
* @route '/create/templates/{postTemplate}/duplicate'
*/
const duplicateForm = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostTemplateController::duplicate
* @see app/Http/Controllers/App/PostTemplateController.php:59
* @route '/create/templates/{postTemplate}/duplicate'
*/
duplicateForm.post = (args: { postTemplate: string | number | { id: string | number } } | [postTemplate: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

duplicate.form = duplicateForm

const templates = {
    index: Object.assign(index, index),
    picker: Object.assign(picker, picker),
    library: Object.assign(library, library),
    store: Object.assign(store, store),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
    duplicate: Object.assign(duplicate, duplicate),
}

export default templates