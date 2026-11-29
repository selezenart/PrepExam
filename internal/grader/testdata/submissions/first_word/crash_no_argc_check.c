/* want: crash */
#include <unistd.h>

/* Never looks at argc: with no arguments argv[1] is NULL. */
int	main(int argc, char **argv)
{
	int	i = 0;

	(void)argc;
	while (argv[1][i] == ' ' || argv[1][i] == '\t')
		i++;
	while (argv[1][i] && argv[1][i] != ' ' && argv[1][i] != '\t')
		write(1, &argv[1][i++], 1);
	write(1, "\n", 1);
	return (0);
}
