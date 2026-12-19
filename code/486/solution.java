class Solver {
    static long solve(long limit) {
        final long mod = 87654321, blocks = 1216562, period = 6*blocks;
        final long inverse = 75785356; // inverse of 200*blocks modulo mod
        int[] base = {84, 116, 148, 180, 214, 250};
        long power = 128, total = 0;
        for (long t = 0; t < blocks; t++) {
            for (int j = 0; j < 6; j++) {
                long n = 6+6*t+j;
                if (n > limit) return total;
                // Shift by whole periods to the first divisible value.
                long shift = (power-2-base[j]-200*t)*inverse%mod;
                if (shift < 0) shift += mod;
                long first = n+period*shift;
                if (first <= limit) total += 1+(limit-first)/(period*mod);
                power = power*2%mod;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
