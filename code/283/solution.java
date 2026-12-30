import java.util.ArrayList;
import java.util.Arrays;

class Solver {
    static int gcd(int x, int y) {
        while (y != 0) {
            int r = x % y;
            x = y;
            y = r;
        }
        return x;
    }

    static void divisors(int n, char[] factor, ArrayList<Integer> values) {
        values.clear();
        values.add(1);
        while (n > 1) {
            int p = n % 2 == 0 ? 2 : factor[n / 2];
            if (p == 0) p = n;
            int size = values.size();
            while (n % p == 0) {
                n /= p;
                int end = values.size();
                for (int j = end - size; j < end; ++j)
                    values.add(values.get(j) * p);
            }
        }
    }

    static long solve(int limit) {
        int bound = 4 * limit * limit;
        // Only odd composites need a stored factor, at most sqrt(bound).
        char[] factor = new char[bound / 2 + 1];
        for (int p = 3; p * p <= bound; p += 2)
            if (factor[p / 2] == 0)
                for (int i = p * p; i <= bound; i += 2 * p)
                    factor[i / 2] = (char) p;

        int[] head = new int[2 * limit];
        Arrays.fill(head, -1);
        ArrayList<Integer> first = new ArrayList<>(), second = new ArrayList<>();
        long total = 0;
        for (int r = 2; r <= limit; r += 2) {
            int square = r * r;
            divisors(square, factor, first);
            int size = first.size();
            int[] next = new int[size];
            for (int x = 1; x * x <= 3 * square; ++x) {
                int g = gcd(x, r), u = x / g, v = r / g;
                int t = u * u + v * v;
                for (int i = 0; i < size; ++i) {
                    int key = first.get(i) % u;
                    next[i] = head[key];
                    head[key] = i;
                }
                divisors(t, factor, second);
                for (int b : second) {
                    int c = t / b;
                    // a must be congruent to -g*c modulo u.
                    int key = (u - g * c % u) % u;
                    for (int i = head[key]; i >= 0; i = next[i]) {
                        int a = first.get(i), h = square / a;
                        long d = (long) a * b, e = (long) h * c;
                        if (d <= e && d >= u * x - r * v && (e + r * v) % u == 0 && gcd(b, h) == 1)
                            total += 2 * (x + (d + e + 2 * r * v) / u);
                    }
                }
                for (int a : first)
                    head[a % u] = -1;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2000));
    }
}
