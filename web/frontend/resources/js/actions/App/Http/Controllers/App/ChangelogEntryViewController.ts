import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ChangelogEntryViewController::store
* @see app/Http/Controllers/App/ChangelogEntryViewController.php:15
* @route '/changelog/{changelogEntry}/views'
*/
export const store = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(args, options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/changelog/{changelogEntry}/views',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\ChangelogEntryViewController::store
* @see app/Http/Controllers/App/ChangelogEntryViewController.php:15
* @route '/changelog/{changelogEntry}/views'
*/
store.url = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return store.definition.url
            .replace('{changelogEntry}', parsedArgs.changelogEntry.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChangelogEntryViewController::store
* @see app/Http/Controllers/App/ChangelogEntryViewController.php:15
* @route '/changelog/{changelogEntry}/views'
*/
store.post = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChangelogEntryViewController::store
* @see app/Http/Controllers/App/ChangelogEntryViewController.php:15
* @route '/changelog/{changelogEntry}/views'
*/
const storeForm = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChangelogEntryViewController::store
* @see app/Http/Controllers/App/ChangelogEntryViewController.php:15
* @route '/changelog/{changelogEntry}/views'
*/
storeForm.post = (args: { changelogEntry: string | number | { id: string | number } } | [changelogEntry: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(args, options),
    method: 'post',
})

store.form = storeForm

const ChangelogEntryViewController = { store }

export default ChangelogEntryViewController