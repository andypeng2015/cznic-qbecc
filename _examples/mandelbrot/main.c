//go:build ignore

/*
 * mandelbrot.c - A simple ASCII Mandelbrot set generator.
 *
 * This program is in the public domain (CC0).
 * It calculates and prints an ASCII art representation of the Mandelbrot set
 * to standard output. It is a single-file, dependency-free C program.
 *
 * Author: A classic example, adapted for clarity.
 * Date: 2025-10-02
 */

#include <stdio.h>

int main(void)
{
	// Dimensions of the output grid
	const int width = 78;
	const int height = 40;

	// Region of the complex plane to render
	const double x_min = -2.0;
	const double x_max = 1.0;
	const double y_min = -1.0;
	const double y_max = 1.0;

	// Scaling factors to map pixels to the complex plane
	const double x_scale = (x_max - x_min) / width;
	const double y_scale = (y_max - y_min) / height;

	const int max_iterations = 1000;

	// ASCII character ramp for visualization
	const char gradient[] = " .,-'`:!~*=&@#$";
	const int gradient_size = sizeof(gradient) - 2;	// -1 for null, -1 for 0-indexing

	printf("--- ASCII Mandelbrot Set ---\n");

	// Loop through each "pixel" in our output grid
	for (int py = 0; py < height; py++) {
		for (int px = 0; px < width; px++) {
			// Map the pixel coordinate to a point in the complex plane (c)
			double cx = x_min + px * x_scale;
			double cy = y_min + py * y_scale;

			// The Mandelbrot iteration variables
			double zx = 0.0;
			double zy = 0.0;
			int iteration = 0;

			// The core Mandelbrot calculation loop
			// z_{n+1} = z_n^2 + c
			while (zx * zx + zy * zy < 4.0
			       && iteration < max_iterations) {
				// (zx + i*zy)^2 = zx^2 - zy^2 + 2*zx*zy*i
				double temp_zx = zx * zx - zy * zy + cx;
				zy = 2 * zx * zy + cy;
				zx = temp_zx;
				iteration++;
			}

			// Choose a character based on how quickly the point escaped
			if (iteration == max_iterations) {
				putchar(' ');	// Inside the set
			} else {
				int char_index = iteration % gradient_size;
				putchar(gradient[char_index]);
			}
		}
		putchar('\n');
	}

	return 0;
}
