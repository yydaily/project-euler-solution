class Solver {
    static long divisor(long a, long b) {
        while (b > 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static String probability(int size, String calls) {
        boolean[] composite = new boolean[size + 1];
        composite[1] = true;
        for (int p = 2; p * p <= size; ++p) {
            if (composite[p]) continue;
            for (int i = p * p; i <= size; i += p) composite[i] = true;
        }
        long[] weights = new long[size + 1];
        for (int i = 1; i <= size; ++i) weights[i] = 1;
        long denominator = size;
        for (int step = 0; step < calls.length(); ++step) {
            if (step > 0) {
                long[] moved = new long[size + 1];
                for (int i = 1; i <= size; ++i) {
                    moved[i > 1 ? i - 1 : 2] += weights[i];
                    moved[i < size ? i + 1 : size - 1] += weights[i];
                }
                weights = moved;
                denominator *= 2;
            }
            for (int i = 1; i <= size; ++i) {
                if (!composite[i] == (calls.charAt(step) == 'P')) weights[i] *= 2;
            }
            denominator *= 3;
        }
        long numerator = 0;
        for (long weight : weights) numerator += weight;
        long g = divisor(numerator, denominator);
        return Long.toString(numerator / g) + "/" + Long.toString(denominator / g);
    }

    public static void main(String[] args) {
        System.out.println(probability(500, "PPPPNNPPPNPPNPN"));
    }
}
