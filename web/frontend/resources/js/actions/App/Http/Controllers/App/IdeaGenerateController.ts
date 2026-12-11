import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
const IdeaGenerateController = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: IdeaGenerateController.url(options),
    method: 'post',
})

IdeaGenerateController.definition = {
    methods: ["post"],
    url: '/create/ideas/generate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
IdeaGenerateController.url = (options?: RouteQueryOptions) => {
    return IdeaGenerateController.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
IdeaGenerateController.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: IdeaGenerateController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
const IdeaGenerateControllerForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: IdeaGenerateController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
IdeaGenerateControllerForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: IdeaGenerateController.url(options),
    method: 'post',
})

IdeaGenerateController.form = IdeaGenerateControllerForm

export default IdeaGenerateController