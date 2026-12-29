class Solver {
    static int period(int n) {
        int root = (int) Math.sqrt(n);
        int m = root, d = n - root * root;
        if (d <= 1)
            return d;  // Perfect square or period one.

        // The first unchanged half-step marks the center of the period.
        for (int length = 2; ; length += 2) {
            int nextM = (root + m) / d * d - m;
            if (nextM == m)
                return length;
            int nextD = (n - nextM * nextM) / d;
            if (nextD == d)
                return length + 1;
            m = nextM;
            d = nextD;
        }
    }

    public static void main(String[] args) {
        int count = 0;
        for (int n = 2; n <= 10000; n++)
            count += period(n) % 2;
        System.out.println(count);
    }
}
