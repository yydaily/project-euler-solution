class Solver {
    static int period(int n) {
        int root = (int) Math.sqrt(n);
        int firstD = n - root * root;
        if (firstD == 0)
            return 0;

        // The first complete quotient after the integer part is (sqrt(n) + root) / firstD.
        int m = root, d = firstD, length = 0;
        do {
            int a = (root + m) / d;
            m = a * d - m;
            d = (n - m * m) / d;
            length++;
        } while (m != root || d != firstD);
        return length;
    }

    public static void main(String[] args) {
        int count = 0;
        for (int n = 2; n <= 10000; n++)
            count += period(n) % 2;
        System.out.println(count);
    }
}
