package cli

const canMount = false

func (a *app) runMounted(argv, env []string, path, text string) error {
	return tr.MountUnsupported.Errorf()
}
