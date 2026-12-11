import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::index
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/members',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::index
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::index
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::index
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::index
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::index
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::index
* @see app/Http/Controllers/App/WorkspaceInviteController.php:23
* @route '/settings/workspace/members'
*/
indexForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::store
* @see app/Http/Controllers/App/WorkspaceInviteController.php:52
* @route '/settings/workspace/members/invites'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/settings/workspace/members/invites',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::store
* @see app/Http/Controllers/App/WorkspaceInviteController.php:52
* @route '/settings/workspace/members/invites'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::store
* @see app/Http/Controllers/App/WorkspaceInviteController.php:52
* @route '/settings/workspace/members/invites'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::store
* @see app/Http/Controllers/App/WorkspaceInviteController.php:52
* @route '/settings/workspace/members/invites'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::store
* @see app/Http/Controllers/App/WorkspaceInviteController.php:52
* @route '/settings/workspace/members/invites'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::destroy
* @see app/Http/Controllers/App/WorkspaceInviteController.php:85
* @route '/settings/workspace/members/invites/{invite}'
*/
export const destroy = (args: { invite: string | number | { id: string | number } } | [invite: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/settings/workspace/members/invites/{invite}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::destroy
* @see app/Http/Controllers/App/WorkspaceInviteController.php:85
* @route '/settings/workspace/members/invites/{invite}'
*/
destroy.url = (args: { invite: string | number | { id: string | number } } | [invite: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { invite: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { invite: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            invite: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        invite: typeof args.invite === 'object'
        ? args.invite.id
        : args.invite,
    }

    return destroy.definition.url
            .replace('{invite}', parsedArgs.invite.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::destroy
* @see app/Http/Controllers/App/WorkspaceInviteController.php:85
* @route '/settings/workspace/members/invites/{invite}'
*/
destroy.delete = (args: { invite: string | number | { id: string | number } } | [invite: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::destroy
* @see app/Http/Controllers/App/WorkspaceInviteController.php:85
* @route '/settings/workspace/members/invites/{invite}'
*/
const destroyForm = (args: { invite: string | number | { id: string | number } } | [invite: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::destroy
* @see app/Http/Controllers/App/WorkspaceInviteController.php:85
* @route '/settings/workspace/members/invites/{invite}'
*/
destroyForm.delete = (args: { invite: string | number | { id: string | number } } | [invite: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::removeMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:103
* @route '/settings/workspace/members/{user}'
*/
export const removeMember = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: removeMember.url(args, options),
    method: 'delete',
})

removeMember.definition = {
    methods: ["delete"],
    url: '/settings/workspace/members/{user}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::removeMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:103
* @route '/settings/workspace/members/{user}'
*/
removeMember.url = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { user: args }
    }

    if (Array.isArray(args)) {
        args = {
            user: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        user: args.user,
    }

    return removeMember.definition.url
            .replace('{user}', parsedArgs.user.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::removeMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:103
* @route '/settings/workspace/members/{user}'
*/
removeMember.delete = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: removeMember.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::removeMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:103
* @route '/settings/workspace/members/{user}'
*/
const removeMemberForm = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: removeMember.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::removeMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:103
* @route '/settings/workspace/members/{user}'
*/
removeMemberForm.delete = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: removeMember.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

removeMember.form = removeMemberForm

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::updateMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:125
* @route '/settings/workspace/members/{user}'
*/
export const updateMember = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: updateMember.url(args, options),
    method: 'put',
})

updateMember.definition = {
    methods: ["put"],
    url: '/settings/workspace/members/{user}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::updateMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:125
* @route '/settings/workspace/members/{user}'
*/
updateMember.url = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { user: args }
    }

    if (Array.isArray(args)) {
        args = {
            user: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        user: args.user,
    }

    return updateMember.definition.url
            .replace('{user}', parsedArgs.user.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::updateMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:125
* @route '/settings/workspace/members/{user}'
*/
updateMember.put = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: updateMember.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::updateMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:125
* @route '/settings/workspace/members/{user}'
*/
const updateMemberForm = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: updateMember.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceInviteController::updateMember
* @see app/Http/Controllers/App/WorkspaceInviteController.php:125
* @route '/settings/workspace/members/{user}'
*/
updateMemberForm.put = (args: { user: string | number } | [user: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: updateMember.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

updateMember.form = updateMemberForm

const WorkspaceInviteController = { index, store, destroy, removeMember, updateMember }

export default WorkspaceInviteController