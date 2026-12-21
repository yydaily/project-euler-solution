class Solver {
    static long solve(int base, int exponent) {
        double limit = exponent*Math.log(base);
        int bound = (int)(limit/Math.log(2))+1;
        boolean[] composite = new boolean[bound+1];
        int[] primes = new int[bound/2+1];
        int size = 0;
        for (int p = 2; p <= bound; ++p) {
            if (composite[p]) continue;
            primes[size++] = p;
            if (p <= bound/p) {
                for (int j = p*p; j <= bound; j += p) composite[j] = true;
            }
        }

        long total = 0;
        int j = size-1;
        for (int i = 0; i < j; ++i) {
            int p = primes[i];
            double logP = Math.log(p);
            while (j > i && primes[j]*logP + p*Math.log(primes[j]) > limit) --j;
            total += j-i;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(800800, 800800));
    }
}
