import java.util.HashSet;
import java.util.Set;

class Solver {
    static int phi(int n) {
        int v = n;
        for (int p = 2; p*p <= n; ++p) {
            if (n % p != 0) continue;
            v -= v / p;
            while (n % p == 0) n /= p;
        }
        if (n > 1) v -= v / n;
        return v;
    }

    static int solve() {
        int speeds[] = {0, 11, 719};
        Set<Integer> denominators = new HashSet<>();
        for (int a : speeds) {
            for (int b : speeds) {
                if (a == b) continue;
                int x = b-a, y = 730-2*a-b;
                int det = Math.abs(719*x - 11*y);
                for (int d = 1; d*d <= det; ++d) {
                    if (det % d != 0) continue;
                    for (int q : new int[]{d, det/d})
                        if ((x-11) % q != 0 || (y-719) % q != 0)
                            denominators.add(q);
                }
            }
        }
        int total = 0;
        for (int q : denominators) total += phi(q);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
