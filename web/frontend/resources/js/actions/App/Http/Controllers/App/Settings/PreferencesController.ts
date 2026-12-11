import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::edit
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
export const edit = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

edit.definition = {
    methods: ["get","head"],
    url: '/settings/preferences',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::edit
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
edit.url = (options?: RouteQueryOptions) => {
    return edit.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::edit
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
edit.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::edit
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
edit.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: edit.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::edit
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
const editForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::edit
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
editForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::edit
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
editForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

edit.form = editForm

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::update
* @see app/Http/Controllers/App/Settings/PreferencesController.php:24
* @route '/settings/preferences'
*/
export const update = (options?: RouteQueryOptions): RouteDefinition<'patch'> => ({
    url: update.url(options),
    method: 'patch',
})

update.definition = {
    methods: ["patch"],
    url: '/settings/preferences',
} satisfies RouteDefinition<["patch"]>

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::update
* @see app/Http/Controllers/App/Settings/PreferencesController.php:24
* @route '/settings/preferences'
*/
update.url = (options?: RouteQueryOptions) => {
    return update.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::update
* @see app/Http/Controllers/App/Settings/PreferencesController.php:24
* @route '/settings/preferences'
*/
update.patch = (options?: RouteQueryOptions): RouteDefinition<'patch'> => ({
    url: update.url(options),
    method: 'patch',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::update
* @see app/Http/Controllers/App/Settings/PreferencesController.php:24
* @route '/settings/preferences'
*/
const updateForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PATCH',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::update
* @see app/Http/Controllers/App/Settings/PreferencesController.php:24
* @route '/settings/preferences'
*/
updateForm.patch = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PATCH',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

update.form = updateForm

const PreferencesController = { edit, update }

export default PreferencesController