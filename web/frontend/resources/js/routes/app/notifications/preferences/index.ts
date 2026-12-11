import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
export const update = (options?: RouteQueryOptions): RouteDefinition<'patch'> => ({
    url: update.url(options),
    method: 'patch',
})

update.definition = {
    methods: ["patch"],
    url: '/settings/profile/notifications',
} satisfies RouteDefinition<["patch"]>

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
update.url = (options?: RouteQueryOptions) => {
    return update.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
update.patch = (options?: RouteQueryOptions): RouteDefinition<'patch'> => ({
    url: update.url(options),
    method: 'patch',
})

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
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
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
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