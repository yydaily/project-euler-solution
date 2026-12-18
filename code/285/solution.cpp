#include <iostream>
#include <cmath>
#include <iomanip>

using namespace std;

double area(double r) {
    return r * r * (acos(-1.0) / 4 - asin(1 / r)) - sqrt(r * r - 1) + 1;
}

double expected(int n) {
    // Combine the two weights for each intermediate radius first.
    double sum = area(n + 0.5) / n, correction = 0;
    for (int k = 1; k < n; ++k) {
        double term = area(k + 0.5) / (double(k) * (k + 1)) - correction;
        double next = sum + term;
        correction = (next - sum) - term;
        sum = next;
    }
    return sum;
}

int main() {
    cout << fixed << setprecision(5) << expected(100000) << '\n';
}
