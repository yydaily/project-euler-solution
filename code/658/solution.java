class Solver {
    static final int MOD = 1000000007;

    static long power(long a, long e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    static long solve(int k, long n) {
        int[] work = new int[k+1];
        int[] primes = new int[(int)Math.sqrt(k)+1], powers = new int[primes.length];
        int size = 0;
        work[1] = 1;
        long exponent = (n+1)%(MOD-1);
        long total = 0, choose = 1, t = 0;
        for (int j = 0; j < k; ++j) {
            long value = work[j];
            if (j >= 2) {
                // Future slots contain powers, earlier slots contain inverses.
                if (value == 0) {
                    value = power(j, exponent);
                    if ((long)j*j < k) {
                        primes[size] = j;
                        powers[size++] = (int)value;
                    }
                }
                for (int i = 0; i < size; ++i) {
                    int p = primes[i];
                    if ((long)p*j >= k) break;
                    work[p*j] = (int)(value*powers[i]%MOD);
                    if (j%p == 0) break;
                }
                work[j] = MOD-(int)((long)(MOD/j)*work[MOD%j]%MOD);
            }
            if (j > 0) choose = choose*(k+2-j)%MOD*work[j]%MOD;
            long words = 1;
            if (j == 1) words = (n+1)%MOD;
            else if (j >= 2) words = (value-1)*work[j-1]%MOD;
            long signedTerm = (k-j)%2 == 0 ? choose : -choose;
            t = (t+(j == 0 ? 1 : 0)+signedTerm+MOD)*500000004%MOD;
            long weight = 1-t;
            total += weight*words%MOD;
        }
        return (total%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000, 1000000000000L));
    }
}
