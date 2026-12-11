import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
const PostAiAssistantController = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: PostAiAssistantController.url(options),
    method: 'post',
})

PostAiAssistantController.definition = {
    methods: ["post"],
    url: '/posts/ai/assist',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
PostAiAssistantController.url = (options?: RouteQueryOptions) => {
    return PostAiAssistantController.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
PostAiAssistantController.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: PostAiAssistantController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
const PostAiAssistantControllerForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: PostAiAssistantController.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
PostAiAssistantControllerForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: PostAiAssistantController.url(options),
    method: 'post',
})

PostAiAssistantController.form = PostAiAssistantControllerForm

export default PostAiAssistantController