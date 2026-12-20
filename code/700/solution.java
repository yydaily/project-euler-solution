class Solver {
    static long coinSum(long step, long modulus) {
        long total = 0;
        while (step != 0) {
            total += step;
            // The next step is -modulus reduced modulo the old step.
            long remainder = modulus % step;
            modulus = step;
            step = remainder == 0 ? 0 : step-remainder;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(coinSum(1504170715041707L, 4503599627370517L));
    }
}
