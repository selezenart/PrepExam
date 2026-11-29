int	max(int *tab, unsigned int len)
{
	int	m;

	if (len == 0)
		return (0);
	m = tab[--len];
	while (len--)
		if (tab[len] > m)
			m = tab[len];
	return (m);
}
