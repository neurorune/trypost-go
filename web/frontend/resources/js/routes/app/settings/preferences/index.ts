import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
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

const preferences = {
    update: Object.assign(update, update),
}

export default preferences