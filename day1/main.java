import java.io.IOException;
import java.nio.file.FileSystems;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Map;
import java.util.function.Function;
import java.util.stream.Collectors;

/**
 * main
 */
public class main {
	public static void main(String[] args) throws IOException {
		Path path = FileSystems.getDefault().getPath("input.txt");
		int p1 = Files.lines(path)
				.mapToInt(line -> Integer.parseInt(line))
				.boxed()
				.collect(Collectors.collectingAndThen(Collectors.groupingBy(Function.identity(), Collectors.counting()),
						counts -> counts.entrySet().stream()
								.sorted(Map.Entry.<Integer, Long>comparingByValue().reversed())
								.limit(3)
								.mapToInt(Map.Entry::getKey)
								.reduce(1, (a, b) -> a * b)));
		System.out.println(p1);

		int p2 = Files.lines(path)
				.mapToInt(line -> Integer.parseInt(line))
				.boxed()
				.collect(Collectors.collectingAndThen(Collectors.groupingBy(Function.identity(), Collectors.counting()),
						counts -> counts.entrySet().stream()
								.sorted(Map.Entry.<Integer, Long>comparingByValue())
								.limit(3)
								.mapToInt(Map.Entry::getKey)
								.reduce(1, (a, b) -> a * b)));
		System.out.println(p2);
	}
}
