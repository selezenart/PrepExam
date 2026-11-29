#include <stdio.h>
#include <stdlib.h>
int	main(int argc, char **argv)
{
	int	a;
	int	b;

	if (argc == 4)
	{
		a = atoi(argv[1]);
		b = atoi(argv[3]);
		switch (argv[2][0])
		{
			case '+': printf("%d", a + b); break;
			case '-': printf("%d", a - b); break;
			case '*': printf("%d", a * b); break;
			case '/': printf("%d", a / b); break;
			case '%': printf("%d", a % b); break;
		}
	}
	printf("\n");
	return (0);
}
