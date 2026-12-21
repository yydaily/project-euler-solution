import java.math.BigInteger;
class Solver {
    static long power(long a, int b, long m) {
        return BigInteger.valueOf(a).modPow(BigInteger.valueOf(b), BigInteger.valueOf(m)).longValueExact();
    }

    static long solve(int a, int n) {
        boolean[] composite = new boolean[n + 1];
        for (int i = 2; i * i <= n; ++i)
            if (!composite[i])
                for (int j = i*i; j <= n; j += i) composite[j] = true;

        long result = 1;
        for (int p = 2; p <= (n+1)/2; ++p) {
            if (composite[p]) continue;
            int e = 0;
            for (int u = n/p; u > 0; u /= p) e += u;
            int v = 1;
            if (p == 2) {
                for (long u = (a % 4 == 1 ? a - 1 : a + 1)/2; u % 2 == 0; u /= 2) ++v;
            } else {
                for (long m = (long)p*p; v < e && power(a, p-1, m) == 1; m *= p) {
                    if (++v == e) break;
                }
            }
            int k = e > v ? e - v : 0;
            if (p == 2 && e >= 2 && a % 4 == 3 && k == 0) k = 1;

            // Only larger exponents from other primes can affect the lcm.
            long step = p;
            for (int i = 0; i < k && step <= n; ++i) step *= p;
            if (p != 2) step *= 2;
            for (long r = step + 1; r <= n; r += step) {
                if (composite[(int)r]) continue;
                int u = (int)r - 1, t = 0;
                while (u % p == 0) u /= p;
                for (long x = power(a, u, r); x != 1; x = power(x, p, r)) ++t;
                if (t > k) k = t;
            }
            result = result * power(p, k, a) % a;
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000007, 10000000));
    }
}
