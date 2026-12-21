class Solver {
    static long power(long a, long e, long mod) {
        long value = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) value = value*a % mod;
            a = a*a % mod;
        }
        return value;
    }

    static long residue(long n, int p) {
        long mod = p*p*p, phi = p*p*(p-1);
        int count = n < 3*p ? (int)n+1 : 3*p;
        long[] diff = new long[count];
        for (int i = 0; i < count; ++i) diff[i] = power(i, n, mod);
        // Keep the unit even when the binomial coefficient is zero modulo p^3.
        long unit = 1, exponent = 0, total = 0;
        for (int j = 0; j < count; ++j) {
            long choose = unit*power(p, exponent, mod) % mod;
            total = (total + choose*diff[0] % mod * power(2, n-j, mod)) % mod;
            if (j+1 == count) break;
            for (int i = 0; i < count-j-1; ++i)
                diff[i] = (diff[i+1]-diff[i]+mod) % mod;
            long a = n-j, b = j+1;
            while (a % p == 0) {
                a /= p;
                ++exponent;
            }
            while (b % p == 0) {
                b /= p;
                --exponent;
            }
            unit = unit*(a % mod) % mod * power(b, phi-1, mod) % mod;
        }
        return total;
    }

    static long solve(long n) {
        long answer = 0, product = 1;
        for (int p : new int[]{83, 89, 97}) {
            long mod = p*p*p, phi = p*p*(p-1);
            long delta = (residue(n, p) - answer % mod + mod) % mod;
            long step = delta*power(product % mod, phi-1, mod) % mod;
            answer += product*step;
            product *= mod;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
