unsigned int	lcm(unsigned int a, unsigned int b)
{
	unsigned long long	x = a;
	unsigned long long	y = b;
	unsigned long long	t;

	if (a == 0 || b == 0)
		return (0);
	while (y)
	{
		t = x % y;
		x = y;
		y = t;
	}
	return ((unsigned int)((unsigned long long)a / x * b));
}
