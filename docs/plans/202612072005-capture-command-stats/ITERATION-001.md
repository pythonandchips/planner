We are now running claude as a child process which I believe we can use to capture better stats from the process when it exits.

If this assumption is correct I want to capture stats for all commands and have them appended to the file rather than have the LLM write the output.

One change for this is that planning will add its stats to the iteration file. The stats for the iteration will come from planning with a complete status.
