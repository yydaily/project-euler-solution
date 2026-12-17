class Solver {
    static long powerOfTen(int exponent, int modulus) {
        long result = 1, base = 10;
        while (exponent > 0) {
            if (exponent % 2 != 0)
                result = result * base % modulus;
            base = base * base % modulus;
            exponent /= 2;
        }
        return result;
    }

    public static void main(String[] args) {
        final int limit = 100_000;
        boolean[] composite = new boolean[limit];
        for (int p = 2; p * p < limit; p++)
            if (!composite[p])
                for (int n = p * p; n < limit; n += p)
                    composite[n] = true;

        int total = 2 + 3 + 5; // These primes never divide R(10^n).
        for (int p = 7; p < limit; p++) {
            if (composite[p])
                continue;
            // Keep only the powers of 2 and 5 in p - 1.
            int rest = p - 1;
            while (rest % 2 == 0)
                rest /= 2;
            while (rest % 5 == 0)
                rest /= 5;
            int exponent = (p - 1) / rest;
            if (powerOfTen(exponent, p) != 1)
                total += p;
        }
        System.out.println(total);
    }
}
