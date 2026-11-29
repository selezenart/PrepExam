/* want: wrong output */
#include <unistd.h>

/* Increments only inside the number branch, so it sticks at 3 printing fizz forever. */
int	main(void)
{
	int	i = 1;

	while (i <= 100)
	{
		if (i % 3 == 0)
			write(1, "fizz\n", 5);
		else
		{
			write(1, "x\n", 2);
			i++;
		}
	}
	return (0);
}
