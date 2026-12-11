import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../wayfinder'
import preferencesA95905 from './preferences'
/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::preferences
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
export const preferences = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: preferences.url(options),
    method: 'get',
})

preferences.definition = {
    methods: ["get","head"],
    url: '/settings/preferences',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::preferences
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
preferences.url = (options?: RouteQueryOptions) => {
    return preferences.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::preferences
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
preferences.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: preferences.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::preferences
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
preferences.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: preferences.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::preferences
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
const preferencesForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: preferences.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::preferences
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
preferencesForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: preferences.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\PreferencesController::preferences
* @see app/Http/Controllers/App/Settings/PreferencesController.php:17
* @route '/settings/preferences'
*/
preferencesForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: preferences.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

preferences.form = preferencesForm

const settings = {
    preferences: Object.assign(preferences, preferencesA95905),
}

export default settings