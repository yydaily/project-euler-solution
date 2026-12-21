import java.util.Arrays;
class Solver {
    static final long mod = 2L*977676779;

    static long weighted(long n, int start, int k, int[] primes) {
        long total = n%mod;
        for (int i = start; i < primes.length; ++i) {
            long p = primes[i];
            if (p*p > n) break;
            long q = n/(p*p), prev = 1;
            for (int e = 2; q > 0; ++e, q /= p) {
                if ((e-1)%k == 0) continue;
                long h = prev*(p-1)%mod;
                prev = prev*p%mod;
                long sub = q < p*p ? q : weighted(q,i+1,k,primes);
                total = (total+h*(sub%mod))%mod;
            }
        }
        return total;
    }

    static long solve(long n) {
        int limit = (int)Math.sqrt(n);
        boolean[] composite = new boolean[limit+1];
        int[] primes = new int[limit+1];
        int size = 0;
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            primes[size++] = p;
            if (p <= limit/p)
                for (int j = p*p; j <= limit; j += p) composite[j] = true;
        }
        primes = Arrays.copyOf(primes, size);
        int end = 0;
        for (long v = n; v > 1; v /= 2) ++end;
        end |= 1;
        long count = (n+1)/2;
        long triangle = n%2 == 1 ? n%mod*((n+1)/2%mod)%mod : n/2%mod*((n+1)%mod)%mod;
        long doubled = count%mod*triangle%mod;
        for (int k = 1; k <= end; k += 2) {
            long copies = k < end ? 1 : count-k/2;
            doubled = (doubled-copies%mod*weighted(n,0,k,primes))%mod;
        }
        return (doubled+mod)%mod/2;
    }

    public static void main(String[] args) {
        System.out.println(solve(33557799775533L));
    }
}
