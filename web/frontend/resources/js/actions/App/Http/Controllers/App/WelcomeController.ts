import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WelcomeController::persona
* @see app/Http/Controllers/App/WelcomeController.php:31
* @route '/welcome/persona'
*/
export const persona = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: persona.url(options),
    method: 'get',
})

persona.definition = {
    methods: ["get","head"],
    url: '/welcome/persona',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::persona
* @see app/Http/Controllers/App/WelcomeController.php:31
* @route '/welcome/persona'
*/
persona.url = (options?: RouteQueryOptions) => {
    return persona.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::persona
* @see app/Http/Controllers/App/WelcomeController.php:31
* @route '/welcome/persona'
*/
persona.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: persona.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::persona
* @see app/Http/Controllers/App/WelcomeController.php:31
* @route '/welcome/persona'
*/
persona.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: persona.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::persona
* @see app/Http/Controllers/App/WelcomeController.php:31
* @route '/welcome/persona'
*/
const personaForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: persona.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::persona
* @see app/Http/Controllers/App/WelcomeController.php:31
* @route '/welcome/persona'
*/
personaForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: persona.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::persona
* @see app/Http/Controllers/App/WelcomeController.php:31
* @route '/welcome/persona'
*/
personaForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: persona.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

persona.form = personaForm

/**
* @see \App\Http\Controllers\App\WelcomeController::storePersona
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
export const storePersona = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storePersona.url(options),
    method: 'post',
})

storePersona.definition = {
    methods: ["post"],
    url: '/welcome/persona',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::storePersona
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
storePersona.url = (options?: RouteQueryOptions) => {
    return storePersona.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::storePersona
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
storePersona.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storePersona.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storePersona
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
const storePersonaForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storePersona.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storePersona
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
storePersonaForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storePersona.url(options),
    method: 'post',
})

storePersona.form = storePersonaForm

/**
* @see \App\Http\Controllers\App\WelcomeController::goals
* @see app/Http/Controllers/App/WelcomeController.php:69
* @route '/welcome/goals'
*/
export const goals = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: goals.url(options),
    method: 'get',
})

goals.definition = {
    methods: ["get","head"],
    url: '/welcome/goals',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::goals
* @see app/Http/Controllers/App/WelcomeController.php:69
* @route '/welcome/goals'
*/
goals.url = (options?: RouteQueryOptions) => {
    return goals.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::goals
* @see app/Http/Controllers/App/WelcomeController.php:69
* @route '/welcome/goals'
*/
goals.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: goals.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::goals
* @see app/Http/Controllers/App/WelcomeController.php:69
* @route '/welcome/goals'
*/
goals.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: goals.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::goals
* @see app/Http/Controllers/App/WelcomeController.php:69
* @route '/welcome/goals'
*/
const goalsForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: goals.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::goals
* @see app/Http/Controllers/App/WelcomeController.php:69
* @route '/welcome/goals'
*/
goalsForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: goals.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::goals
* @see app/Http/Controllers/App/WelcomeController.php:69
* @route '/welcome/goals'
*/
goalsForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: goals.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

goals.form = goalsForm

/**
* @see \App\Http\Controllers\App\WelcomeController::storeGoals
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
export const storeGoals = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeGoals.url(options),
    method: 'post',
})

storeGoals.definition = {
    methods: ["post"],
    url: '/welcome/goals',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::storeGoals
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
storeGoals.url = (options?: RouteQueryOptions) => {
    return storeGoals.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::storeGoals
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
storeGoals.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeGoals.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storeGoals
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
const storeGoalsForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeGoals.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storeGoals
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
storeGoalsForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeGoals.url(options),
    method: 'post',
})

storeGoals.form = storeGoalsForm

/**
* @see \App\Http\Controllers\App\WelcomeController::software
* @see app/Http/Controllers/App/WelcomeController.php:107
* @route '/welcome/software'
*/
export const software = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: software.url(options),
    method: 'get',
})

software.definition = {
    methods: ["get","head"],
    url: '/welcome/software',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::software
* @see app/Http/Controllers/App/WelcomeController.php:107
* @route '/welcome/software'
*/
software.url = (options?: RouteQueryOptions) => {
    return software.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::software
* @see app/Http/Controllers/App/WelcomeController.php:107
* @route '/welcome/software'
*/
software.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: software.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::software
* @see app/Http/Controllers/App/WelcomeController.php:107
* @route '/welcome/software'
*/
software.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: software.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::software
* @see app/Http/Controllers/App/WelcomeController.php:107
* @route '/welcome/software'
*/
const softwareForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: software.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::software
* @see app/Http/Controllers/App/WelcomeController.php:107
* @route '/welcome/software'
*/
softwareForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: software.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::software
* @see app/Http/Controllers/App/WelcomeController.php:107
* @route '/welcome/software'
*/
softwareForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: software.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

software.form = softwareForm

/**
* @see \App\Http\Controllers\App\WelcomeController::storeSoftware
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
export const storeSoftware = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeSoftware.url(options),
    method: 'post',
})

storeSoftware.definition = {
    methods: ["post"],
    url: '/welcome/software',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::storeSoftware
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
storeSoftware.url = (options?: RouteQueryOptions) => {
    return storeSoftware.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::storeSoftware
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
storeSoftware.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storeSoftware.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storeSoftware
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
const storeSoftwareForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeSoftware.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storeSoftware
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
storeSoftwareForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storeSoftware.url(options),
    method: 'post',
})

storeSoftware.form = storeSoftwareForm

/**
* @see \App\Http\Controllers\App\WelcomeController::plan
* @see app/Http/Controllers/App/WelcomeController.php:148
* @route '/welcome/plan'
*/
export const plan = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: plan.url(options),
    method: 'get',
})

plan.definition = {
    methods: ["get","head"],
    url: '/welcome/plan',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::plan
* @see app/Http/Controllers/App/WelcomeController.php:148
* @route '/welcome/plan'
*/
plan.url = (options?: RouteQueryOptions) => {
    return plan.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::plan
* @see app/Http/Controllers/App/WelcomeController.php:148
* @route '/welcome/plan'
*/
plan.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: plan.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::plan
* @see app/Http/Controllers/App/WelcomeController.php:148
* @route '/welcome/plan'
*/
plan.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: plan.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::plan
* @see app/Http/Controllers/App/WelcomeController.php:148
* @route '/welcome/plan'
*/
const planForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: plan.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::plan
* @see app/Http/Controllers/App/WelcomeController.php:148
* @route '/welcome/plan'
*/
planForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: plan.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::plan
* @see app/Http/Controllers/App/WelcomeController.php:148
* @route '/welcome/plan'
*/
planForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: plan.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

plan.form = planForm

/**
* @see \App\Http\Controllers\App\WelcomeController::storePlan
* @see app/Http/Controllers/App/WelcomeController.php:163
* @route '/welcome/plan'
*/
export const storePlan = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storePlan.url(options),
    method: 'post',
})

storePlan.definition = {
    methods: ["post"],
    url: '/welcome/plan',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::storePlan
* @see app/Http/Controllers/App/WelcomeController.php:163
* @route '/welcome/plan'
*/
storePlan.url = (options?: RouteQueryOptions) => {
    return storePlan.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::storePlan
* @see app/Http/Controllers/App/WelcomeController.php:163
* @route '/welcome/plan'
*/
storePlan.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: storePlan.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storePlan
* @see app/Http/Controllers/App/WelcomeController.php:163
* @route '/welcome/plan'
*/
const storePlanForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storePlan.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::storePlan
* @see app/Http/Controllers/App/WelcomeController.php:163
* @route '/welcome/plan'
*/
storePlanForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: storePlan.url(options),
    method: 'post',
})

storePlan.form = storePlanForm

/**
* @see \App\Http\Controllers\App\WelcomeController::subscriptionRequired
* @see app/Http/Controllers/App/WelcomeController.php:188
* @route '/welcome/subscription-required'
*/
export const subscriptionRequired = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: subscriptionRequired.url(options),
    method: 'get',
})

subscriptionRequired.definition = {
    methods: ["get","head"],
    url: '/welcome/subscription-required',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::subscriptionRequired
* @see app/Http/Controllers/App/WelcomeController.php:188
* @route '/welcome/subscription-required'
*/
subscriptionRequired.url = (options?: RouteQueryOptions) => {
    return subscriptionRequired.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::subscriptionRequired
* @see app/Http/Controllers/App/WelcomeController.php:188
* @route '/welcome/subscription-required'
*/
subscriptionRequired.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: subscriptionRequired.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::subscriptionRequired
* @see app/Http/Controllers/App/WelcomeController.php:188
* @route '/welcome/subscription-required'
*/
subscriptionRequired.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: subscriptionRequired.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::subscriptionRequired
* @see app/Http/Controllers/App/WelcomeController.php:188
* @route '/welcome/subscription-required'
*/
const subscriptionRequiredForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscriptionRequired.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::subscriptionRequired
* @see app/Http/Controllers/App/WelcomeController.php:188
* @route '/welcome/subscription-required'
*/
subscriptionRequiredForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscriptionRequired.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::subscriptionRequired
* @see app/Http/Controllers/App/WelcomeController.php:188
* @route '/welcome/subscription-required'
*/
subscriptionRequiredForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscriptionRequired.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

subscriptionRequired.form = subscriptionRequiredForm

const WelcomeController = { persona, storePersona, goals, storeGoals, software, storeSoftware, plan, storePlan, subscriptionRequired }

export default WelcomeController