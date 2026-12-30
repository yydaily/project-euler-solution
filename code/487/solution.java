class Solver {
    static long power(long a, long e, long p) {
        long value = 1;
        for (; e > 0; e >>= 1) {
            if ((e&1) != 0) value = value*a%p;
            a = a*a%p;
        }
        return value;
    }

    static long evaluate(int k, long n, long p) {
        int d = k+2;
        long x = n%p, running = 0, fact = 1;
        long[] sample = new long[d+1], prefix = new long[d+1], invfact = new long[d+1];
        // Compute i^k once per prime, then generate composites by their least prime.
        int[] primes = new int[d];
        int size = 0;
        sample[1] = 1;
        for (int i = 2; i <= d; i++) {
            if (sample[i] == 0) {
                primes[size++] = i;
                sample[i] = power(i,k,p);
            }
            for (int t = 0; t < size; t++) {
                int q = primes[t];
                if (i*q > d) break;
                sample[i*q] = sample[i]*sample[q]%p;
                if (i%q == 0) break;
            }
        }

        prefix[0] = 1;
        for (int i = 1; i <= d; i++) {
            running = (running+sample[i])%p;
            sample[i] = (sample[i-1]+running)%p;
            prefix[i] = prefix[i-1]*(x-i+1)%p;
            fact = fact*i%p;
        }
        invfact[d] = power(fact,p-2,p);
        for (int i = d; i > 0; i--) invfact[i-1] = invfact[i]*i%p;

        // The denominator at node i is (-1)^(d-i) i! (d-i)!.
        long suffix = 1, result = 0;
        for (int i = d; i >= 0; i--) {
            long term = sample[i]*prefix[i]%p*suffix%p*invfact[i]%p*invfact[d-i]%p;
            result += (d-i)%2 == 0 ? term : -term;
            suffix = suffix*(x-i)%p;
        }
        return (result%p+p)%p;
    }

    static long solve() {
        long total = 0;
        for (long p = 2000000001; p < 2000002000; p += 2) {
            long j = 3;
            while (j*j <= p && p%j != 0) j += 2;
            if (j*j > p) total += evaluate(10000,1000000000000L,p);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
