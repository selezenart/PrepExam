#include <stdio.h>
int	main(int argc, char **argv)
{
	int	seen[256] = {0};

	if (argc == 3)
		for (int a = 1; a <= 2; a++)
			for (unsigned char *s = (unsigned char *)argv[a]; *s; s++)
				if (!seen[*s]++)
					putchar(*s);
	putchar('\n');
	return (0);
}
