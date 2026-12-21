class Solver {
    static long solve(int k) {
        boolean[] composite = new boolean[(k+1)/2];
        for (int p = 3; p*p <= k; p += 2)
            if (!composite[p/2])
                for (int j = p*p; j <= k; j += 2*p) composite[j/2] = true;

        long total = 2;
        while (total <= k) total *= 2;
        for (int p = 3; p <= k; p += 2) {
            if (composite[p/2]) continue;
            long power = p;
            while (power*p <= k) power *= p;
            total = total*power % 1000000007;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
