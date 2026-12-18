import java.util.Arrays;

class Solver {
    static final int USERS = 1_000_000;
    static final int[] window = new int[55];
    static int index = 0;

    static int nextNumber() {
        int i = index % 55;
        long k = ++index;
        if (k <= 55) {
            window[i] = (int) ((100003 - 200003 * k + 300007 * k * k * k) % USERS);
        } else {
            // Slot i holds S(k-55), and i+31 holds S(k-24).
            window[i] = (window[i] + window[(i + 31) % 55]) % USERS;
        }
        return window[i];
    }

    static int find(int[] parent, int x) {
        while (parent[x] >= 0) {
            if (parent[parent[x]] >= 0) parent[x] = parent[parent[x]];
            x = parent[x];
        }
        return x;
    }

    public static void main(String[] args) {
        // Each root stores the negative size of its component.
        int[] parent = new int[USERS];
        Arrays.fill(parent, -1);
        int pm = 524287, calls = 0;
        while (-parent[pm] < 990000) {
            int a = nextNumber();
            int b = nextNumber();
            if (a == b) continue;
            ++calls;
            a = find(parent, a);
            b = find(parent, b);
            if (a == b) continue;
            if (parent[a] > parent[b]) {
                int tmp = a;
                a = b;
                b = tmp;
            }
            parent[a] += parent[b];
            parent[b] = a;
            if (pm == b) pm = a;
        }
        System.out.println(calls);
    }
}
