#include <cmath>
#include <cstdio>

double expected(double x) {
    return 1 + (2.0 / 3) * std::log(x) - (2.0 / 9) * (1 - 1 / (x * x * x));
}

int main() {
    std::printf("%.10f\n", expected(40));
}
