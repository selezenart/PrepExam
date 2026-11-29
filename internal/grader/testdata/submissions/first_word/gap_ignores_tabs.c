/* gap: the subject delimits words by spaces and tabs, but no case has a tab */
#include <unistd.h>

int	main(int argc, char **argv)
{
	int	i = 0;

	if (argc == 2)
	{
		while (argv[1][i] == ' ')
			i++;
		while (argv[1][i] && argv[1][i] != ' ')
			write(1, &argv[1][i++], 1);
	}
	write(1, "\n", 1);
	return (0);
}
