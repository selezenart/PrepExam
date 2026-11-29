/* want: wrong output */
/* Skips ' ' but none of \t \n \v \f \r. */
int	ft_atoi(const char *str)
{
	int	sign = 1;
	int	n = 0;

	while (*str == ' ')
		str++;
	if (*str == '-' || *str == '+')
		if (*str++ == '-')
			sign = -1;
	while (*str >= '0' && *str <= '9')
		n = n * 10 + (*str++ - '0');
	return (n * sign);
}
