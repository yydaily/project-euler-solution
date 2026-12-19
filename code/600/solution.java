class Solver {
    static long solve(int n) {
        int[] coeff = {1};
        // Replace every denominator by 1-z^12.
        for (int step : new int[]{1, 2, 3, 4, 6}) {
            int size = coeff.length;
            int[] next = new int[size+12-step];
            for (int i = 0; i < size; ++i)
                for (int shift = 0; shift < 12; shift += step)
                    next[i+shift] += coeff[i];
            coeff = next;
        }
        long total = 0;
        for (int i = 0; i < coeff.length && i <= n-6; ++i) {
            if ((n-6-i)%12 != 0) continue;
            long k = (n-6-i)/12;
            long ways = (k+1)*(k+2)*(k+3)*(k+4)/24;
            total += coeff[i]*ways;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(55106));
    }
}
