class Solver {
    static final long mod = 1111211113;

    static long visit(int n, int s, int r, int start, java.util.List<Integer> primes,
              long[] weight, long[] inv) {
        long ways = 1, subtotal = weight[r];
        for (int i = 1; i <= Math.min(s,n)-r; ++i) {
            ways = ways*(s-r-i+1) % mod;
            subtotal += ways*inv[i] % mod * weight[r+i];
        }
        long total = subtotal % mod;
        int limit = n/r;
        for (int j = start; j < primes.size(); ++j) {
            int p = primes.get(j), power = p;
            int prev = 1, count = p == 2 ? 2 : (p+1)/2;
            if (count > limit) break;
            while (count <= limit) {
                total += visit(n,s*power,r*count,j+1,primes,weight,inv);
                int next = p == 2 ? 2*count : prev + power*(p-1)/2;
                prev = count;
                count = next;
                power *= p;
            }
        }
        return total % mod;
    }

    static long solve(int n) {
        int bound = 2*n;
        java.util.List<Integer> primes = new java.util.ArrayList<>();
        int[] prime = new int[bound+1];
        for (int p = 2; p <= bound; ++p)
            if (prime[p] == 0) {
                primes.add(p);
                for (int j = p; j <= bound; j += p) prime[j] = p;
            }
        long[] mu = new long[n+1], inv = new long[n+1], weight = new long[n+1];
        mu[1] = inv[1] = 1;
        for (int i = 2; i <= n; ++i) {
            int p = prime[i];
            mu[i] = i/p % p == 0 ? 0 : -mu[i/p];
            inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
        }
        for (int i = 2; i <= n; ++i) {
            mu[i] += mu[i-1];
            inv[i] = inv[i]*inv[i-1] % mod;
        }
        for (int i = 1; i <= n; ++i) weight[i] = mu[n/i];

        return (visit(n,1,1,0,primes,weight,inv) + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
