#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	const char	*s;
	const char	*t;

	if (argc == 3)
	{
		s = argv[1];
		for (t = argv[2]; *s && (t = strchr(t, *s)); t++)
			s++;
		if (!*s)
			printf("%s", argv[1]);
	}
	printf("\n");
	return (0);
}
