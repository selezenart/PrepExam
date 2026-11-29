/* want: wrong output */
/* Compares by subtracting, which overflows for INT_MIN against INT_MAX. */
void	sort_int_tab(int *tab, unsigned int size)
{
	unsigned int	i;
	int				tmp;
	int				swapped = 1;

	while (swapped)
	{
		swapped = 0;
		i = 0;
		while (i + 1 < size)
		{
			if (tab[i] - tab[i + 1] > 0)
			{
				tmp = tab[i];
				tab[i] = tab[i + 1];
				tab[i + 1] = tmp;
				swapped = 1;
			}
			i++;
		}
	}
}
