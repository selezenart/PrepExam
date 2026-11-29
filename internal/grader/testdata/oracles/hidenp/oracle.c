#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	const char	*s;
	const char	*t;

	if (argc != 3)
	{
		printf("\n");
		return (0);
	}
	s = argv[1];
	for (t = argv[2]; *s && (t = strchr(t, *s)); t++)
		s++;
	printf("%d\n", *s == '\0');
	return (0);
}
