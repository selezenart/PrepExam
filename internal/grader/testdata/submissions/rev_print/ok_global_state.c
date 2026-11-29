/* want: OK */
#include <unistd.h>

static int	g_len;

static void	measure(char *s)
{
	g_len = 0;
	while (s[g_len])
		g_len++;
}

int	main(int argc, char **argv)
{
	if (argc == 2)
	{
		measure(argv[1]);
		while (g_len--)
			write(1, &argv[1][g_len], 1);
	}
	write(1, "\n", 1);
	return (0);
}
