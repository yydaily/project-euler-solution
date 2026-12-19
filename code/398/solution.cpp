#include <cstdio>

double tail(int n, int m, int shift) {
    if (n - shift < m) return 0;
    double ratio = 1;
    for (int i = 1; i < m; ++i)
        ratio *= (double)(n - i - shift) / (n - i);
    return ratio;
}

double expected(int n, int m) {
    double sum = 0, error = 0;
    for (int t = 0; t <= (n - m) / (m - 1); ++t) {
        double a = tail(n, m, (m - 1) * t);
        double b = tail(n, m, m * t);
        double term = (a + (m - 1) * (a - b)) - error;
        double next = sum + term;
        error = (next - sum) - term;
        sum = next;
    }
    return sum;
}

int main() {
    std::printf("%.5f\n", expected(10000000, 100));
}
