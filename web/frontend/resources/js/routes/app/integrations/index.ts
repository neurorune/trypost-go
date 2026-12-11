import google from './google'
import canva from './canva'

const integrations = {
    google: Object.assign(google, google),
    canva: Object.assign(canva, canva),
}

export default integrations