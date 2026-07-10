package discovery

// discoverEWSoftware intentionally finds nothing in default mode: the spec
// gives no deterministic default-mode root for en-US_User.dic, only that it
// must be accepted "in known EWSoftware, Visual Studio Spell Checker,
// solution, or user dictionary paths." This format is reachable via
// --deep's path-gated candidate matching.
func discoverEWSoftware(_ Env) Result {
	return Result{}
}
