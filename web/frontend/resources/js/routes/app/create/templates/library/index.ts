import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\LibraryTemplateController::duplicate
* @see app/Http/Controllers/App/LibraryTemplateController.php:19
* @route '/create/templates/library/{key}/duplicate'
*/
export const duplicate = (args: { key: string | number } | [key: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

duplicate.definition = {
    methods: ["post"],
    url: '/create/templates/library/{key}/duplicate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\LibraryTemplateController::duplicate
* @see app/Http/Controllers/App/LibraryTemplateController.php:19
* @route '/create/templates/library/{key}/duplicate'
*/
duplicate.url = (args: { key: string | number } | [key: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { key: args }
    }

    if (Array.isArray(args)) {
        args = {
            key: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        key: args.key,
    }

    return duplicate.definition.url
            .replace('{key}', parsedArgs.key.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\LibraryTemplateController::duplicate
* @see app/Http/Controllers/App/LibraryTemplateController.php:19
* @route '/create/templates/library/{key}/duplicate'
*/
duplicate.post = (args: { key: string | number } | [key: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LibraryTemplateController::duplicate
* @see app/Http/Controllers/App/LibraryTemplateController.php:19
* @route '/create/templates/library/{key}/duplicate'
*/
const duplicateForm = (args: { key: string | number } | [key: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LibraryTemplateController::duplicate
* @see app/Http/Controllers/App/LibraryTemplateController.php:19
* @route '/create/templates/library/{key}/duplicate'
*/
duplicateForm.post = (args: { key: string | number } | [key: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

duplicate.form = duplicateForm

const library = {
    duplicate: Object.assign(duplicate, duplicate),
}

export default library