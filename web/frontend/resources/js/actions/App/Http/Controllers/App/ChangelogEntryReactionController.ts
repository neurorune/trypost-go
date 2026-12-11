import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ChangelogEntryReactionController::update
* @see app/Http/Controllers/App/ChangelogEntryReactionController.php:16
* @route '/changelog/{changelogEntry}/reaction'
*/
export const update = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/changelog/{changelogEntry}/reaction',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\ChangelogEntryReactionController::update
* @see app/Http/Controllers/App/ChangelogEntryReactionController.php:16
* @route '/changelog/{changelogEntry}/reaction'
*/
update.url = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { changelogEntry: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { changelogEntry: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            changelogEntry: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        changelogEntry: typeof args.changelogEntry === 'object'
        ? args.changelogEntry.id
        : args.changelogEntry,
    }

    return update.definition.url
            .replace('{changelogEntry}', parsedArgs.changelogEntry.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChangelogEntryReactionController::update
* @see app/Http/Controllers/App/ChangelogEntryReactionController.php:16
* @route '/changelog/{changelogEntry}/reaction'
*/
update.put = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\ChangelogEntryReactionController::update
* @see app/Http/Controllers/App/ChangelogEntryReactionController.php:16
* @route '/changelog/{changelogEntry}/reaction'
*/
const updateForm = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChangelogEntryReactionController::update
* @see app/Http/Controllers/App/ChangelogEntryReactionController.php:16
* @route '/changelog/{changelogEntry}/reaction'
*/
updateForm.put = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

update.form = updateForm

const ChangelogEntryReactionController = { update }

export default ChangelogEntryReactionController