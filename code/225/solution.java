import java.util.ArrayList;
import java.util.List;

class Solver {
    static boolean avoidsZero(int n) {
        int a = 1, b = 1, c = 1;
        do {
            int next = (a + b + c) % n;
            if (next == 0) return false;
            a = b;
            b = c;
            c = next;
        } while (a != b || b != c);
        // Equal residues restart the same sequence scaled by a unit modulo n.
        return true;
    }

    public static void main(String[] args) {
        List<Integer> bases = new ArrayList<>();
        int remaining = 124;
        for (int n = 3; ; n += 2) {
            boolean known = false;
            for (int d : bases) {
                if (n % d == 0) {
                    known = true;
                    break;
                }
            }
            if (!known) {
                if (!avoidsZero(n)) continue;
                bases.add(n);
            }
            if (--remaining == 0) {
                System.out.println(n);
                return;
            }
        }
    }
}
