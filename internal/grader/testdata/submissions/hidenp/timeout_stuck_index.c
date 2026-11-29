/* want: timeout */
#include <unistd.h>

/* Forgets to advance through the second string when a character does not match. */
int	main(int argc, char **argv)
{
	int	i = 0;
	int	j = 0;

	if (argc != 3)
	{
		write(1, "\n", 1);
		return (0);
	}
	while (argv[1][i] && argv[2][j])
	{
		if (argv[1][i] == argv[2][j])
		{
			i++;
			j++;
		}
	}
	write(1, argv[1][i] ? "0\n" : "1\n", 2);
	return (0);
}
